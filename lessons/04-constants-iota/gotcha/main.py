from dataclasses import dataclass
from enum import Enum


class Role(Enum):
    ADMIN = 0
    EDITOR = 1
    VIEWER = 2


@dataclass
class User:
    name: str
    role: Role


u = User(name="guest")  # the role is set later, after sign-up
if u.role == Role.ADMIN:
    print(u.name, "can delete everything")
else:
    print(u.name, "has limited access")
