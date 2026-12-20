import io
import sys
from typing import Protocol


# Structural, like Go's, but checked only by a type checker such as mypy.
class LineWriter(Protocol):
    def write(self, s: str, /) -> int: ...


def report(w: LineWriter, items: list[str]) -> None:
    for i, item in enumerate(items, start=1):
        w.write(f"{i}. {item}\n")


items = ["plug", "socket"]

# Two standard library objects; neither mentions LineWriter.
report(sys.stdout, items)

sb = io.StringIO()
report(sb, items)
print(f"StringIO holds {sb.getvalue()!r}")
