import fcntl
import json
import os
import pty
import struct
import subprocess
import sys
import termios

from terminal_io import Terminal

binary, home, executable, shell = sys.argv[1:5]
automatic_setup = sys.argv[5:] == ["setup"]
settings = os.path.join(home, ".config", "cfgm")
os.makedirs(settings)
store = os.path.join(settings, "environment.json")
with open(store, "w") as file:
    json.dump({"CFGM_USER_INITIAL": "loaded-at-shell-init"}, file)
os.chmod(store, 0o600)
env = dict(HOME=home, XDG_CONFIG_HOME=os.path.join(home, ".config"),
           TERM="xterm-256color", CFGM_DELETE="remove-me", LANG="C.UTF-8",
           CFGM_TEST_BINARY=binary,
           PATH=os.path.dirname(binary) + os.pathsep + os.environ["PATH"])
if automatic_setup:
    startup = {"bash": os.path.join(home, ".bashrc"),
               "zsh": os.path.join(home, ".zshrc"),
               "fish": os.path.join(home, ".config", "fish", "config.fish")}[shell]
    os.makedirs(os.path.dirname(startup), exist_ok=True)
    original = "# user startup configuration\n" + ("set -gx CFGM_STARTUP original-file-loaded\n" if shell == "fish" else "export CFGM_STARTUP=original-file-loaded\n")
    with open(startup, "w") as file:
        file.write(original)
    # An older installation earlier on PATH must not intercept the installed
    # wrapper, including when the selected executable contains quotes/spaces.
    old_bin = os.path.join(home, "old-installation")
    os.makedirs(old_bin)
    with open(os.path.join(old_bin, "cfgm"), "w") as file:
        file.write("#!/bin/sh\nprintf 'WRONG_CFGM_EXECUTABLE\\n' >&2\nexit 91\n")
    os.chmod(os.path.join(old_bin, "cfgm"), 0o700)
    env["PATH"] = old_bin + os.pathsep + env["PATH"]
    first = subprocess.run([binary, "setup", "--shell", shell, "--yes"], env=env, capture_output=True, text=True)
    assert first.returncode == 0, first.stderr
    assert "Restart your shell" in first.stdout
    second = subprocess.run([binary, "setup", "--shell", shell, "--yes"], env=env, capture_output=True, text=True)
    assert second.returncode == 0 and "already configured" in second.stdout, second.stderr
    with open(startup) as file:
        installed = file.read()
    assert installed.startswith(original) and installed.count("# >>> cfgm shell integration >>>") == 1
if shell == "fish":
    script = """command "$CFGM_TEST_BINARY" shell-init fish | source
cfgm
printf 'SESSION=<%s> INITIAL=<%s>\n' "$CFGM_SESSION" "$CFGM_USER_INITIAL"
if set -q CFGM_DELETE
    exit 21
end
command "$CFGM_TEST_BINARY" env-script fish | source
printf 'PERSISTENT=<%s>\n' "$CFGM_USER_NEW"
"""
    if automatic_setup:
        script = script.split("\n", 1)[1] + "printf 'STARTUP=<%s>\\n' \"$CFGM_STARTUP\"\n"
    args = [executable, "--no-config", "-c", script]
    if automatic_setup:
        args = [executable, "-i", "-c", script]
else:
    script = """eval "$(command "$CFGM_TEST_BINARY" shell-init SHELL_NAME)"
cfgm
printf 'SESSION=<%s> INITIAL=<%s>\n' "$CFGM_SESSION" "$CFGM_USER_INITIAL"
test "${CFGM_DELETE+exists}" != exists || exit 21
eval "$(command "$CFGM_TEST_BINARY" env-script SHELL_NAME)"
printf 'PERSISTENT=<%s>\n' "$CFGM_USER_NEW"
""".replace("SHELL_NAME", shell)
    args = [executable, "--noprofile", "--norc", "-c", script] if shell == "bash" else [executable, "-f", "-c", script]
    if automatic_setup:
        script = script.split("\n", 1)[1] + "printf 'STARTUP=<%s>\\n' \"$CFGM_STARTUP\"\n"
        args = [executable, "--noprofile", "-i", "-c", script] if shell == "bash" else [executable, "-i", "-c", script]

pid, master = pty.fork()
if pid == 0:
    os.chdir(home)
    os.execve(executable, args, env)
fcntl.ioctl(master, termios.TIOCSWINSZ, struct.pack("HHHH", 40, 140, 0, 0))
terminal = Terminal(pid, master)
try:
    terminal.wait_for(b"Ctrl+O config")
    os.write(master, b"\x14")  # Ctrl+T
    terminal.wait_for(b"Shell integration active")
    os.write(master, b"a")
    terminal.wait_for(b"Add environment variable")
    os.write(master, b"CFGM_SESSION\t")
    # Bracketed paste preserves shell metacharacters as literal input.
    value = b"personal 'value' $HOME"
    os.write(master, b"\x1b[200~" + value + b"\x1b[201~")
    os.write(master, b"\x13")  # Ctrl+S
    terminal.wait_for(b"Saved CFGM_SESSION")
    os.write(master, b"/CFGM_DELETE\r")
    terminal.wait_for(b"Filter: CFGM_DELETE")
    os.write(master, b"d")
    terminal.wait_for(b"Delete environment variable")
    os.write(master, b"y")
    terminal.wait_for(b"Deleted CFGM_DELETE")
    os.write(master, b"\x1b")  # Clear filter
    terminal.wait_for(b"CFGM_USER_INITIAL")
    os.write(master, b"a")
    terminal.wait_for(b"Add environment variable")
    os.write(master, b"CFGM_USER_NEW\tpersistent-value\t\x1b[C\x13")
    terminal.wait_for(b"Saved CFGM_USER_NEW in User")
    with open(store) as file:
        assert json.load(file) == {"CFGM_USER_INITIAL": "loaded-at-shell-init", "CFGM_USER_NEW": "persistent-value"}
    # Edit the selected User variable, Tab from Value to Scope, then switch
    # left to Session. This must remove persistence without losing its value.
    os.write(master, b"e")
    terminal.wait_for(b"Edit environment variable")
    os.write(master, b"\t\x1b[D\x13")
    terminal.wait_for(b"Saved CFGM_USER_NEW in Session")
    with open(store) as file:
        assert json.load(file) == {"CFGM_USER_INITIAL": "loaded-at-shell-init"}
    # Persist the original session variable through the same edit dialog.
    os.write(master, b"/CFGM_SESSION\r")
    terminal.wait_for(b"Filter: CFGM_SESSION")
    os.write(master, b"e")
    terminal.wait_for(b"Edit environment variable")
    os.write(master, b"\t \x13")  # Space also switches scope while editing.
    terminal.wait_for(b"Saved CFGM_SESSION in User")
    with open(store) as file:
        assert json.load(file) == {"CFGM_USER_INITIAL": "loaded-at-shell-init", "CFGM_SESSION": value.decode()}
    os.write(master, b"q")
    terminal.wait_for(b"PERSISTENT=<persistent-value>")
    assert b"SESSION=<personal 'value' $HOME> INITIAL=<loaded-at-shell-init>" in terminal.transcript
    terminal.wait_for_exit()
    if automatic_setup:
        assert b"STARTUP=<original-file-loaded>" in terminal.transcript
        assert b"WRONG_CFGM_EXECUTABLE" not in terminal.transcript
    print(shell + ": session set/unset reached parent shell; edit dialog changed User to Session and Session to User")
    if automatic_setup:
        print(shell + ": automatic setup loaded on restart; original startup preserved; older executable on PATH bypassed")
finally:
    terminal.close()
