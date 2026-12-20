def describe(v: object) -> str:
    match v:
        case None:
            return "nothing"
        case int():
            return f"int {v}, doubled {v * 2}"
        case str():
            return f'string "{v}", {len(v.encode())} bytes'
        case list():
            return f"slice of {len(v)} ints"
        case _:
            return f"something else: {v}"


for v in [42, "héllo", [1, 2, 3], None, 2.5]:
    print(describe(v))

v: object = "hi"
print("string?", v if isinstance(v, str) else "", isinstance(v, str))
print("int?", v if isinstance(v, int) else 0, isinstance(v, int))
