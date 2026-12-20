import gc
import weakref


class Handle:
    def __init__(self, name):
        self.name = name


registry = {}  # every open handle, for a debug page
cleaned = 0


def on_cleanup():
    global cleaned
    cleaned += 1


def open_handle(name):
    h = Handle(name)
    registry[name] = h
    weakref.finalize(h, on_cleanup)  # runs when h is collected
    return h


for name in "abc":
    open_handle(name)  # used and dropped at once
gc.collect()
print("handles cleaned up:", cleaned, "of 3")
print("still in the registry:", len(registry))
