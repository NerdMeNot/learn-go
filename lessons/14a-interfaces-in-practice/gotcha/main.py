class Response:
    """Stands in for the server's response: it can write and flush."""

    def __init__(self) -> None:
        self.body = ""
        self.flushed = False

    def write(self, s: str) -> None:
        self.body += s

    def flush(self) -> None:
        self.flushed = True


class StatusRecorder:
    """Wraps a response to remember the status code."""

    def __init__(self, w: Response) -> None:
        self.w = w
        self.status = 200

    def write(self, s: str) -> None:
        self.w.write(s)

    def write_header(self, code: int) -> None:
        self.status = code


def events(w) -> None:
    w.write("event: 1\n")
    if hasattr(w, "flush"):
        w.flush()


def log_status(handler):
    def wrapped(w) -> None:
        rec = StatusRecorder(w)
        handler(rec)
        print("status:", rec.status)
    return wrapped


w = Response()
log_status(events)(w)
print("flushed:", str(w.flushed).lower())
