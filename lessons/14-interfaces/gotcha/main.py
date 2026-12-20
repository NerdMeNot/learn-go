class AgeError(Exception):
    pass


def check_age(age: int) -> AgeError | None:
    if age < 0 or age > 150:
        return AgeError(f"age {age} is out of range")
    return None


def validate(name: str, age: int) -> Exception | None:
    if name == "":
        return ValueError("name is empty")
    if age == 0:
        return None  # the age is optional
    return check_age(age)


err = validate("Ana", 30)
if err is not None:
    print("invalid:", err)
else:
    print("valid")
