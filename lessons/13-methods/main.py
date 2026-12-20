class Celsius(float):
    def fahrenheit(self) -> float:
        return self * 9 / 5 + 32


class Counter:
    def __init__(self, name: str) -> None:
        self.name = name
        self.n = 0

    def describe(self) -> str:
        return f"{self.name}={self.n}"

    def add(self, k: int) -> None:
        self.n += k  # self is always a reference to the object


boiling = Celsius(100)
print("boiling:", f"{boiling.fahrenheit():g}")

c = Counter("visits")
c.add(2)
c.add(3)
print("counter:", c.describe())
