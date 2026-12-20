# Python has no declaration without a value; these are each type's "empty" value.
count = int()
price = float()
name = str()
done = bool()
print(f"count={count} price={price} name={name!r} done={done}")

n = 7
half = n / 2  # / on two ints gives a float
print("half:", half)
print("back to int:", int(half))
print("as text:", str(n) + " items")
