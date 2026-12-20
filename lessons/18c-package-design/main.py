# A module's top level runs from top to bottom when it is first imported.
# base has to come first: reading total's line before base exists is a NameError.


def trace(name: str, v: int) -> int:
    print("set", name, "=", v)
    return v


base = trace("base", 21)
total = trace("total", base * 2)

# Top-level code plays the part of Go's init.
print("init: total is", total)


def main() -> None:
    print("main: total is", total)


if __name__ == "__main__":
    main()
