def process(name: str, data: bytes) -> str | None:
    print("open", name)
    try:
        print("lock")
        try:
            print("fourth byte:", data[3])
        finally:
            print("unlock")
    except IndexError as e:
        return f"process {name}: caught: {e}"
    finally:
        print("close", name)
    return None


print("result:", process("good.gif", b"GIF89a"))
print("result:", process("bad.gif", b"GI"))
