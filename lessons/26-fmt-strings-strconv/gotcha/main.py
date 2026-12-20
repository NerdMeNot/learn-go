class Celsius(float):
    def __str__(self):
        return f"{self}°C"


t = Celsius(21.5)
print("now:", t)
