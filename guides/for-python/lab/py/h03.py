from dataclasses import dataclass, field

ages = {"ana": 31}
try:
    print(ages["bob"])
except KeyError as e:
    print("KeyError:", e)


@dataclass
class Index:
    words: dict[str, int] = field(default_factory=dict)


idx = Index()
idx.words["go"] = 1
print(idx.words)
