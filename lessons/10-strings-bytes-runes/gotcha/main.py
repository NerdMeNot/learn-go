def shorten(s, n):
    if len(s) <= n:
        return s
    return s[:n] + "…"


for name in ["Ana Lima", "José Álvarez", "Zoë"]:
    print(shorten(name, 4))
