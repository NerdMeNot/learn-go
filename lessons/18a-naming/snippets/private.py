class Account:
    def __init__(self):
        self._owner = "Ana"  # "private" by convention
        self.__secret = "s3"  # name-mangled to _Account__secret


a = Account()
print("_owner from outside:", a._owner)  # allowed: the underscore is only a hint
print("mangled name:", a._Account__secret)
print("__secret there?", hasattr(a, "__secret"))
