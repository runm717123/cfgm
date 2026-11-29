"""Measure the native Unix binary on an isolated five-discovered/20-custom fixture."""
import fcntl
import hashlib
import json
import os
import pathlib
import pty
import select
import signal
import statistics
import struct
import subprocess
import sys
import tempfile
import termios
import time

binary = os.path.abspath(sys.argv[1])
relative_catalog = sys.argv[2]
with tempfile.TemporaryDirectory(prefix="cfgm-metrics-") as directory:
    home = pathlib.Path(directory)
    paths = [home / ".codex/config.toml", home / ".config/opencode/opencode.json",
             home / ".gitconfig", home / ".config/fish/config.fish", home / ".config/nvim/init.lua"]
    custom = [home / f"fixtures/custom-{i}.toml" for i in range(20)]
    for path in paths + custom:
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text("name = 'fixture_marker'\n")
    catalog = home / relative_catalog
    catalog.parent.mkdir(parents=True, exist_ok=True)
    catalog.write_text("applications:\n  - id: custom\n    name: Custom\n    paths:\n" +
                       "".join("      - '" + str(path) + "'\n" for path in custom))
    snapshots = {path: hashlib.sha256(path.read_bytes()).hexdigest() for path in paths + custom + [catalog]}
    env = dict(os.environ, HOME=str(home), XDG_CONFIG_HOME=str(home / ".config"), TERM="xterm-256color")
    timings = []
    for trial in range(10):
        started = time.monotonic()
        pid, master = pty.fork()
        if pid == 0:
            os.execve(binary, [binary], env)
        fcntl.ioctl(master, termios.TIOCSWINSZ, struct.pack("HHHH", 40, 140, 0, 0))
        try:
            output = b""
            while b"fixture_marker" not in output:
                if time.monotonic() - started > 5:
                    raise RuntimeError("startup timed out: " + repr(output[-2000:]))
                ready, _, _ = select.select([master], [], [], .05)
                if ready:
                    output += os.read(master, 65536)
            timings.append(time.monotonic() - started)
            if trial == 9:
                # Drain the PTY during idle so output backpressure cannot affect memory.
                until = time.monotonic() + 30
                while time.monotonic() < until:
                    ready, _, _ = select.select([master], [], [], .1)
                    if ready:
                        os.read(master, 65536)
                rss_kib = int(subprocess.check_output(["ps", "-o", "rss=", "-p", str(pid)]).strip())
            os.write(master, b"q")
            deadline = time.monotonic() + 5
            while True:
                exited, status = os.waitpid(pid, os.WNOHANG)
                if exited:
                    assert os.waitstatus_to_exitcode(status) == 0
                    break
                if time.monotonic() > deadline:
                    raise RuntimeError("exit timed out")
                time.sleep(.01)
        finally:
            try:
                os.kill(pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
            os.close(master)
    unchanged = all(hashlib.sha256(path.read_bytes()).hexdigest() == digest for path, digest in snapshots.items())
    print(json.dumps({"platform": sys.platform, "terminal": "PTY xterm-256color 140x40", "builtin_files": 5,
                      "custom_files": 20, "startup_seconds": timings, "median_seconds": statistics.median(timings),
                      "rss_kib_after_30_seconds": rss_kib, "all_bytes_unchanged": unchanged}, indent=2))
