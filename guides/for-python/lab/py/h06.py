from dataclasses import dataclass


@dataclass
class User:
    name: str
    age: int


users = [User("ana", 31), User("bob", 40)]
for u in users:
    u.age += 1  # u is the object in the list, not a copy
print(users)
