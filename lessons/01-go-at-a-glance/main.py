def greet(name: str) -> str:
    return "Hello, " + name + "!"


def divide(a: int, b: int) -> tuple[int, int]:
    return a // b, a % b


def main() -> None:
    print(greet("Ada"))

    total = 0
    for n in range(1, 5):
        total += n
    print("total:", total)

    q, r = divide(17, 5)
    print(f"17 / 5 = {q} remainder {r}")

    names = ["Ada", "Grace"]
    for i, name in enumerate(names):
        if i > 0:
            print("then", name)
        else:
            print("first", name)


main()
