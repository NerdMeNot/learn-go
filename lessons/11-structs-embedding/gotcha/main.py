from dataclasses import dataclass


@dataclass
class User:
    name: str
    active: bool = False


users = [User("ana"), User("bo")]
for u in users:
    u.active = True
print(users)
