# Python 3.12+ syntax for type parameters. The hints are for checkers such as mypy;
# Python itself does not check them when the program runs.
def largest[T](xs: list[T]) -> T:
    best = xs[0]
    for x in xs[1:]:
        if x > best:
            best = x
    return best


class Stack[T]:
    def __init__(self) -> None:
        self.items: list[T] = []

    def push(self, x: T) -> None:
        self.items.append(x)

    def pop(self) -> T | None:
        return self.items.pop() if self.items else None


print("largest int:", largest([3, 9, 4]))
print("largest string:", largest(["pear", "apple", "fig"]))

s: Stack[str] = Stack()
s.push("a")
s.push("b")
print("pop:", s.pop())
s.pop()
print("pop on empty:", s.pop())
