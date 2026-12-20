import gc
import sys


class Node:
    pass


a = Node()
print("references to a:", sys.getrefcount(a) - 1)  # minus the argument itself
del a  # the count reaches zero: freed now, no collector involved

# The collector is only for cycles, which reference counting can't free.
x, y = Node(), Node()
x.other, y.other = y, x
del x, y
print("cycle collector thresholds:", gc.get_threshold())
print("objects in the cycle just freed by gc.collect():", gc.collect())
