class Cart {
  items = 0;
  total = 0;

  add(price: number): void {
    this.items++;
    this.total += price;
  }
}

const cart = new Cart();
cart.add(12);
cart.add(3);
console.log("items:", cart.items, "total:", cart.total);
