from typing import Protocol


class Setter(Protocol):
    def set(self, s: str) -> None: ...


class Celsius:
    def __init__(self) -> None:
        self.value = 0.0

    def set(self, s: str) -> None:
        self.value = float(s)

    def __repr__(self) -> str:
        return str(self.value)


# Python has no zero value of T: the class itself is passed, and calling it
# makes each new object.
def parse_all[T: Setter](cls: type[T], xs: list[str]) -> list[T]:
    out = [cls() for _ in xs]
    for o, s in zip(out, xs):
        o.set(s)
    return out


print(parse_all(Celsius, ["21.5", "19"]))
