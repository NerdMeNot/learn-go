# Python 3.12+ syntax: map and fold declare their own type parameters (U, A).
# The hints are for checkers such as mypy; Python itself does not check them.
from collections.abc import Callable
from dataclasses import dataclass


class List[T](list[T]):
    def filter(self, keep: Callable[[T], bool]) -> "List[T]":
        return List(x for x in self if keep(x))

    def map[U](self, f: Callable[[T], U]) -> "List[U]":
        return List(f(x) for x in self)

    def fold[A](self, init: A, f: Callable[[A, T], A]) -> A:
        acc = init
        for x in self:
            acc = f(acc, x)
        return acc


@dataclass
class Invoice:
    id: str
    amount: int
    paid: bool

    def is_paid(self) -> bool:
        return self.paid


invoices = List([Invoice("INV-1", 120, True), Invoice("INV-2", 80, False), Invoice("INV-3", 230, True)])

# Invoice.is_paid is a plain function that takes the invoice as self.
paid = invoices.filter(Invoice.is_paid).map(lambda i: i.amount).fold(0, lambda s, n: s + n)
print("paid total:", paid)

ids = invoices.map(lambda i: i.id)
print(f"ids: {list(ids)} ({type(ids).__name__})")
