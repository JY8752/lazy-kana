"""Drive the tracing demo by sending SGR mouse input to the live game's PTY."""

import errno
import fcntl
import os
import pty
import select
import struct
import termios
import time
import tty

# Follow the left and right strokes of い in glyph coordinates.
STROKES = (
    [(x, y) for y in range(8) for x in (0, 1)]
    + [(1, 8), (1, 9), (2, 9), (1, 10), (2, 10), (2, 11), (3, 11)]
    + [(2, 12), (3, 12), (3, 13), (4, 13), (4, 12), (5, 12), (5, 13), (6, 12), (6, 11)]
    + [(7, 11), (6, 10), (7, 10), (7, 9), (7, 8)],
    [(12, 1), (12, 2), (13, 2), (13, 3), (14, 3), (14, 4), (15, 4)]
    + [(14, 5), (15, 5), (15, 6), (16, 6), (15, 7), (16, 7), (16, 8)]
    + [(16, 9), (17, 9), (16, 10), (17, 10), (16, 11), (17, 11)],
)


def inputs(rows, columns):
    left, top = (columns - 36) // 2, (rows - 14) // 2
    yield 0, b"6"
    yield 0.6, b" "
    for stroke in STROKES:
        for index, (col, row) in enumerate(stroke):
            x, y = left + 2 * col + 1, top + row + 1
            button = 0 if index == 0 else 32
            delay = 0.7 if index == 0 else 0.032
            yield delay, f"\x1b[<{button};{x};{y}M".encode()
        yield 0.032, f"\x1b[<0;{x};{y}m".encode()
    yield 2, b"\x03"


def play():
    size = fcntl.ioctl(0, termios.TIOCGWINSZ, b"\0" * 8)
    rows, columns, *_ = struct.unpack("HHHH", size)
    settings = termios.tcgetattr(0)
    pid, terminal = pty.fork()
    if pid == 0:
        fcntl.ioctl(0, termios.TIOCSWINSZ, size)
        os.execvp("go", ["go", "run", "."])

    events = iter(inputs(rows, columns))
    pending, deadline = None, None
    waiting_for_menu = True
    output = b""
    try:
        tty.setraw(0)
        while True:
            timeout = None if deadline is None else max(0, deadline - time.monotonic())
            ready, _, _ = select.select([0, terminal], [], [], timeout)
            if terminal in ready:
                try:
                    data = os.read(terminal, 65536)
                except OSError as error:
                    if error.errno != errno.EIO:
                        raise
                    break
                if not data:
                    break
                os.write(1, data)
                if waiting_for_menu:
                    output = (output + data)[-4096:]
                    if b"Enter " in output:
                        waiting_for_menu = False
                        _, pending = next(events)
                        deadline = time.monotonic()
            if 0 in ready:
                data = os.read(0, 4096)
                if not data:
                    break
                os.write(terminal, data)
            if deadline is not None and time.monotonic() >= deadline:
                os.write(terminal, pending)
                event = next(events, None)
                if event is None:
                    deadline = None
                else:
                    delay, pending = event
                    deadline = time.monotonic() + delay
    finally:
        termios.tcsetattr(0, termios.TCSANOW, settings)
        os.close(terminal)
        os.waitpid(pid, 0)


if __name__ == "__main__":
    play()
