class Cart:
    def __init__(self) -> None:
        self.items = 0
        self.total = 0

    def add(self, price: int) -> None:
        self.items += 1
        self.total += price


cart = Cart()
cart.add(12)
cart.add(3)
print("items:", cart.items, "total:", cart.total)
