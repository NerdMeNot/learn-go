import sys
from dataclasses import dataclass


@dataclass(slots=True)
class Point:
    x: int
    y: int


def new_point(x, y):
    return Point(x, y)


n = 7
kept = []  # outlives every call

before = sys.getallocatedblocks()
for _ in range(100_000):
    p = new_point(n, n)  # used and dropped: freed at once by its reference count
    n = p.x + p.y - n
del p
print("blocks still allocated per call:")
print("  used and dropped:", round((sys.getallocatedblocks() - before) / 100_000))

before = sys.getallocatedblocks()
for _ in range(100_000):
    kept.append(new_point(n, n))
print("  stored in a list:", round((sys.getallocatedblocks() - before) / 100_000))
