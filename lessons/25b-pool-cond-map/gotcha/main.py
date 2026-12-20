pool = []  # spare buffers


def greeting(name):
    buf = pool.pop() if pool else bytearray()
    buf.clear()
    buf += f"hello, {name}".encode()
    pool.append(buf)  # back in the pool...
    return memoryview(buf)  # ...and a view of its bytes, without a copy


first = greeting("ana")
second = greeting("bo")
print(bytes(first).decode())
print(bytes(second).decode())
