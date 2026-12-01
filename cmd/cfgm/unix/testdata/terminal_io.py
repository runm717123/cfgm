import errno
import os
import select
import signal
import time


class Terminal:
    def __init__(self, pid, master):
        self.pid = pid
        self.master = master
        self.transcript = b""
        self.status = None

    def read_output(self, timeout=.05):
        ready, _, _ = select.select([self.master], [], [], timeout)
        if not ready:
            return b""
        try:
            chunk = os.read(self.master, 65536)
        except OSError as error:
            if error.errno == errno.EIO:
                return None
            raise
        if not chunk:
            return None
        self.transcript += chunk
        if b"\x1b[6n" in chunk:
            os.write(self.master, b"\x1b[1;1R")
        if b"\x1b[c" in chunk:
            os.write(self.master, b"\x1b[?1;2c")
        return chunk

    def wait_for(self, token, timeout=5):
        data = b""
        deadline = time.monotonic() + timeout
        while time.monotonic() < deadline:
            chunk = self.read_output()
            if chunk is None:
                break
            data += chunk
            if token in data:
                return
        raise AssertionError(f"missing {token!r} output={self.transcript[-12000:]!r}")

    def wait_for_exit(self, timeout=5):
        deadline = time.monotonic() + timeout
        while time.monotonic() < deadline:
            pid, status = os.waitpid(self.pid, os.WNOHANG)
            if pid:
                self.status = status
                code = os.waitstatus_to_exitcode(status)
                if code != 0:
                    raise AssertionError(f"exit status {code} output={self.transcript[-12000:]!r}")
                return
            # The child may still be writing its final frame or terminal queries.
            self.read_output(.02)
        raise AssertionError(f"normal exit timed out output={self.transcript[-12000:]!r}")

    def close(self):
        try:
            if self.status is None:
                try:
                    os.kill(self.pid, signal.SIGKILL)
                except ProcessLookupError:
                    pass
                os.waitpid(self.pid, 0)
        finally:
            os.close(self.master)
