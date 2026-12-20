for i in range(3):
    print(i, end=" ")
print()

n = 1
while n < 100:
    n *= 3
print("n:", n)

for i, word in enumerate(["go", "is", "fun"]):
    print(i, word)

if (size := len("gopher")) > 5:  # the walrus operator
    print("long word:", size)

for day in ["sat", "mon"]:
    match day:
        case "sat" | "sun":
            print(day, "weekend")
        case _:
            print(day, "weekday")
