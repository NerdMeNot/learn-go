import io


class Server:
    # One constructor; a default argument stands in for overloads.
    def __init__(self, addr, timeout=30.0):
        if not addr:
            raise ValueError("server: empty address")
        self.addr = addr
        self.timeout = timeout


s = Server("localhost:8080")
print("server:", s.addr, f"{s.timeout:g}s")

try:
    Server("", timeout=5.0)
except ValueError as e:
    print("error:", e)

b = io.StringIO()  # made by calling its class, like every Python object
b.write("made by a constructor, ")
b.write("ready")
print(b.getvalue())
