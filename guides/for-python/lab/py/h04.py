class User:
    def __init__(self, name):
        self.name = name


users = {"ana": User("ana")}


def find(name):
    return users.get(name)  # None when there is no such user


print(find("ana").name)
print(find("bob").name)
