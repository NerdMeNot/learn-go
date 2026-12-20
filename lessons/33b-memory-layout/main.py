import ctypes


# Python objects have no field layout you control; ctypes describes C structs.
class Loose(ctypes.Structure):
    _fields_ = [("active", ctypes.c_bool), ("id", ctypes.c_int64), ("admin", ctypes.c_bool)]


class Tight(ctypes.Structure):
    _fields_ = [("id", ctypes.c_int64), ("active", ctypes.c_bool), ("admin", ctypes.c_bool)]


print("Loose:", ctypes.sizeof(Loose), "bytes; id at offset", Loose.id.offset)
print("Tight:", ctypes.sizeof(Tight), "bytes; id at offset", Tight.id.offset)
