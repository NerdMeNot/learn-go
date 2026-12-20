# divmod returns one value, a tuple, which you can keep or unpack.
pair = divmod(7, 2)
print(pair, type(pair).__name__)

q, r = pair
first, *rest = [1, 2, 3]
print(q, r, first, rest)

# The count is checked when this line runs.
a, b, c = divmod(7, 2)
