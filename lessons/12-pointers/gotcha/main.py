from dataclasses import dataclass


@dataclass
class User:
    name: str
    age: int


def find(users: list[User], name: str) -> User | None:
    for u in users:
        if u.name == name:
            return u
    return None


users = [User("ana", 30), User("bo", 25)]
print("ana is", find(users, "ana").age)
print("cy is", find(users, "cy").age)
