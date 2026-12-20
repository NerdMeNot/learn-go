import math
from typing import Protocol


# A Protocol is checked by shape, like a Go interface (by a type checker
# such as mypy; Python itself does not check it at run time).
class Shape(Protocol):
    def area(self) -> float: ...


class Rect:
    def __init__(self, w: float, h: float) -> None:
        self.w, self.h = w, h

    def area(self) -> float:
        return self.w * self.h


class Circle:
    def __init__(self, r: float) -> None:
        self.r = r

    def area(self) -> float:
        return math.pi * self.r * self.r


def total(shapes: list[Shape]) -> float:
    return sum(s.area() for s in shapes)


shapes: list[Shape] = [Rect(3, 4), Circle(1)]
for s in shapes:
    print(f"area: {s.area():.2f}")
print(f"total: {total(shapes):.2f}")
