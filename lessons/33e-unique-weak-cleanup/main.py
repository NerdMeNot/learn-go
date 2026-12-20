import sys

countries = ["Germany", "Netherlands", "United Kingdom"]
n = 1_000_000

# Slicing and joining makes a fresh string object, as reading a file would.
plain = [countries[i % 3][:1] + countries[i % 3][1:] for i in range(n)]
print("string objects, plain:   ", len({id(s) for s in plain}))
interned = [sys.intern(s) for s in plain]  # one canonical object per value
del plain
print("string objects, interned:", len({id(s) for s in interned}))
print("same country, same object:", interned[0] is interned[3])
