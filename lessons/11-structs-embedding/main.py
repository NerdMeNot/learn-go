from dataclasses import dataclass, replace


@dataclass
class Point:
    x: int
    y: int


p = Point(x=1, y=2)
q = replace(p, x=10)  # a copy; q = p would share one object

print("p:", p)
print("q:", q)
print("p == Point(1, 2):", p == Point(1, 2))
