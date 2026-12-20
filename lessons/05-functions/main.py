def div_mod(a, b):
    return a // b, a % b  # a tuple


def total(*nums):  # nums is a tuple
    return sum(nums)


def counter():
    count = 0

    def next_():
        nonlocal count
        count += 1
        return count

    return next_


q, r = div_mod(17, 5)
print("17 / 5:", q, "remainder", r)

print("sum:", total(1, 2, 3), total())
nums = [4, 5, 6]
print("sum of a slice:", total(*nums))

shout = str.upper  # a function is a value
print("shout:", shout("go"))

nxt = counter()
nxt()
nxt()
print("count:", nxt())
