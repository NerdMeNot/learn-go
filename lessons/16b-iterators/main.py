def fib():
    a, b = 0, 1
    while True:
        yield a
        a, b = b, a + b


small = []
for n in fib():
    if n > 50:
        break
    small.append(n)
print("under 50:", small)

steps = ["mix", "bake", "eat"]
for i, s in reversed(list(enumerate(steps))):
    print("undo", i, s)
