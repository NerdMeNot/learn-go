import logging


class Order:
    formatted = 0  # how many times an order was turned into text

    def __init__(self, id):
        self.id = id

    def __str__(self):
        Order.formatted += 1
        return f"order {self.id}"


logging.basicConfig(level=logging.INFO)  # debug logging is off
log = logging.getLogger("shop")
orders = [Order(1000 + i) for i in range(1000)]

for order in orders:
    log.debug(f"processing {order}")  # the f-string is built before debug() is called
print("f-string, orders formatted:", Order.formatted)

Order.formatted = 0
for order in orders:
    log.debug("processing %s", order)  # formatted only if the line is written
print("%s argument, orders formatted:", Order.formatted)
