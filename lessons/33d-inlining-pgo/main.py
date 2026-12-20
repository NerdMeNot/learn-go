import dis
import tracemalloc


class Point:
    __slots__ = ("x", "y")

    def __init__(self, x, y):
        self.x, self.y = x, y


def new_point(x, y):
    return Point(x, y)


def use():
    p = new_point(1, 2)
    return p.x + p.y


# CPython runs the bytecode as written: the call to new_point stays a call.
calls = [i.argval for i in dis.get_instructions(use) if i.opname == "LOAD_GLOBAL"]
print("use() still calls new_point:", "new_point" in calls)

tracemalloc.start()
before = tracemalloc.take_snapshot()
kept = [new_point(i, 2) for i in range(1000)]  # keep them, so they can be counted
after = tracemalloc.take_snapshot()
size = sum(s.size_diff for s in after.compare_to(before, "filename"))
print("each Point is a heap object:", size >= 1000 * 32)
