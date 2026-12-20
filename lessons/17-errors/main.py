class OutOfRange(ValueError):
    pass


def parse_port(s: str) -> int:
    try:
        n = int(s)
    except ValueError as e:
        raise ValueError(f"parse port {s!r}: {e}") from e
    if not 1 <= n <= 65535:
        raise OutOfRange(f"parse port {s!r}: port out of range")
    return n


for s in ["8080", "eighty", "70000"]:
    try:
        port = parse_port(s)
    except OutOfRange as e:
        print("out of range:", e)
        continue
    except ValueError as e:
        print("error:", e)
        continue
    print("port:", port)
