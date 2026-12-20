from dataclasses import dataclass


@dataclass
class Point:
    x: int
    y: int


p = Point(3, 4)
print(p, type(p).__name__)
print(f"[{3.14159:5.1f}] [{'go':<5}] [{42:05d}] {'hi'!r}")

parts = [s.strip() for s in "ana, 30 ,  Lisbon".split(",")]
print(len(parts), "|".join(parts))

age = int(parts[1])
print("age:", age + 1, None)

try:
    int("thirty")
except ValueError as e:
    print("error:", e)

print("".join(f"{i};" for i in range(3)))
