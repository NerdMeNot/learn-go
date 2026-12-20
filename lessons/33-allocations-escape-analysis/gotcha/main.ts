class Order {
  static formatted = 0; // how many times an order was turned into text
  constructor(public id: number) {}
  toString() {
    Order.formatted++;
    return `order ${this.id}`;
  }
}

const debugEnabled = false; // debug logging is off
function debug(message: string) {
  if (debugEnabled) console.error(message);
}

const orders = Array.from({ length: 1000 }, (_, i) => new Order(1000 + i));
for (const order of orders) debug(`processing ${order}`); // built before debug() runs
console.log("template literal, orders formatted:", Order.formatted);
