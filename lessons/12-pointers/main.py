# Python has no pointers. To let a function change a caller's number,
# return the new value (or put the number inside an object).
def double(n: int) -> int:
    return n * 2


x = 21
print("x:", x)
x = 22
print("x after x = 22:", x)

x = double(x)
print("x after x = double(x):", x)

none = None
print("none is None:", none is None)
