import fcntl
import os
import pty
import struct
import sys
import termios
from pathlib import Path

from terminal_io import Terminal


binary, home_arg, editor, _, catalog_arg = sys.argv[1:]
home = Path(home_arg)
catalog = Path(catalog_arg)
project = home / "project"
local = project / "src"
empty_path = home / "empty-path"
empty_path.mkdir()


def write(path, text):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text)


plugin = local / "plugins" / "review-tools" / "plugin.json"
write(plugin, '{"name": "review-tools"}\n')
write(plugin.parent / "README.md", "plugin documentation\n")
write(local / "CLAUDE.md", "sharedneedle in local instructions\n")
write(project / "AGENTS.md", "parent instructions\n")
write(home / ".config" / "other" / "settings.json", '{"key": "sharedneedle"}\n')
write(catalog, f'applications:\n  - id: plugin-fixture\n    paths:\n      - "{plugin}"\n')

env = dict(
    os.environ,
    HOME=str(home),
    XDG_CONFIG_HOME=str(home / ".config"),
    CODEX_HOME=str(home / ".codex"),
    CLAUDE_CONFIG_DIR=str(home / ".claude"),
    VISUAL=editor,
    PATH=str(empty_path),
    TERM="xterm-256color",
)


def launch():
    pid, master = pty.fork()
    if pid == 0:
        os.chdir(local)
        os.execve(binary, [binary], env)
    fcntl.ioctl(master, termios.TIOCSWINSZ, struct.pack("HHHH", 40, 145, 0, 0))
    return Terminal(pid, master)


def send(terminal, keys):
    os.write(terminal.master, keys)


term = launch()
try:
    term.wait_for(b"Configuration tree")
    send(term, b"\x14")
    term.wait_for(b"1 Scopes")
    send(term, b"\x14")
    term.wait_for(b"sharedneedle in local instructions")

    send(term, b"/sharedneedle")
    term.wait_for(b"0 files found")
    send(term, b"\t")
    term.wait_for(b"1 matching lines")
    send(term, b"\x1b")
    term.wait_for(b"Agent configuration tree")

    send(term, b"/plugin[.]json")
    term.wait_for(b"> ~/project/src/plugins/review-tools/plugin.json")
    send(term, b"\x05")
    term.wait_for(b"Plugin files are read-only in cfgm.")
    send(term, b"\r")
    term.wait_for(b"AI Agent Configuration / Search")
    send(term, b"\r")
    term.wait_for(b"Plugin file")
    send(term, b"e")
    term.wait_for(b"Plugin files are read-only in cfgm.")
    send(term, b"\r")
    term.wait_for(b"Agent configuration tree")
    assert plugin.read_text() == '{"name": "review-tools"}\n'

    send(term, b"/config[.]toml")
    term.wait_for(b"> ~/.codex/config.toml")
    send(term, b"\r")
    term.wait_for(b"before")
    send(term, b"e")
    term.wait_for(b"editor_saved")
    assert (home / ".codex" / "config.toml").read_text() == "name = 'editor_saved'\n"

    write(local / ".agents" / "skills" / "new-skill" / "SKILL.md", "fresh skill\n")
    send(term, b"r")
    term.wait_for(b"Skills")
    send(term, b"/new-skill")
    term.wait_for(b"SKILL.md")
    send(term, b"\r")
    term.wait_for(b"fresh skill")

    send(term, b"q")
    term.wait_for_exit()
finally:
    term.close()

term = launch()
try:
    term.wait_for(b"Agent configuration tree")
    send(term, b"\x14")
    term.wait_for(b"Configuration tree")
    send(term, b"/plugin[.]json")
    term.wait_for(b"> ~/project/src/plugins/review-tools/plugin.json")
    send(term, b"\x05")
    term.wait_for(b"editor_saved")
    assert plugin.read_text() == "name = 'editor_saved'\n"
    send(term, b"\x1b")
    term.wait_for(b"Configuration tree")
    send(term, b"q")
    term.wait_for_exit()
finally:
    term.close()
