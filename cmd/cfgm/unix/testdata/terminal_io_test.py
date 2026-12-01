import os
import pty
import sys
import unittest

from terminal_io import Terminal


class TerminalTest(unittest.TestCase):
    def test_drains_output_while_waiting_for_exit(self):
        pid, master = pty.fork()
        if pid == 0:
            # This exceeds the PTY buffer, so exiting requires an active reader.
            sys.stdout.buffer.write(b"x" * 1024 * 1024)
            sys.stdout.buffer.flush()
            os._exit(0)
        terminal = Terminal(pid, master)
        try:
            terminal.wait_for_exit()
        finally:
            terminal.close()


if __name__ == "__main__":
    unittest.main()
