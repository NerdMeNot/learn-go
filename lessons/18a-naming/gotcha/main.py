class Temp:
    def __init__(self, celsius):
        self.celsius = celsius

    # Go's name for this method, in Python: print never calls it.
    def String(self):
        return f"{self.celsius:.1f}°C"


t = Temp(21.5)
print("temperature:", t)
