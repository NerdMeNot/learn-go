import json
from dataclasses import asdict, dataclass, field


@dataclass
class User:
    name: str
    age: int
    tags: list[str] = field(default_factory=list)


body = '{"name": "Ana", "age": 30, "tags": ["admin", "dev"]}'

u = User(**json.loads(body))  # an unexpected key raises TypeError here
print("decoded:", u)
print("next year:", u.age + 1)

u.age += 1
print("encoded:", json.dumps(asdict(u), separators=(",", ":")))
