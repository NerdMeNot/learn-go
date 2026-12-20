with open("notes.txt", "w") as f:
    f.write("buy milk\ncall ana\n\nfix bike\n")

with open("notes.txt", "rb") as f:  # the whole file at once
    data = f.read()
print(f"{len(data)} bytes, {data.count(b'\n')} lines")

with open("notes.txt") as f:  # or a line at a time
    for n, line in enumerate(f, start=1):
        line = line.rstrip("\n")
        if line:
            print(f"{n}: {line}")

try:
    open("missing.txt").read()
except FileNotFoundError as e:
    print(e)
    print("does not exist?", True)
