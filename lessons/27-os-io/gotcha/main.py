with open("app.log", "w") as f:
    f.write("start\n" + "x" * 100_000 + "\nend\n")

lines = 0
with open("app.log") as f:
    for line in f:
        lines += 1
print("lines:", lines)
