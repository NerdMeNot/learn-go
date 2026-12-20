def connect(host, port=5432, timeout=10.0):
    return f"{host}:{port} timeout={timeout}"


print(connect("db"))
print(connect("db", timeout=2.5))
