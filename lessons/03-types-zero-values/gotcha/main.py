from dataclasses import dataclass


@dataclass
class Plan:
    name: str
    days: int


p = Plan(name="monthly", days=30)
ms = p.days * 24 * 60 * 60 * 1000
print("trial length in ms:", ms)
