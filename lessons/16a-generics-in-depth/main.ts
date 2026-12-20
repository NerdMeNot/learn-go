// map and fold declare their own type parameters (U, A), as generic methods do in Go 1.27.
class List<T> {
  constructor(readonly items: T[]) {}

  filter(keep: (x: T) => boolean): List<T> {
    return new List(this.items.filter(keep));
  }

  map<U>(f: (x: T) => U): List<U> {
    return new List(this.items.map(f));
  }

  fold<A>(init: A, f: (acc: A, x: T) => A): A {
    return this.items.reduce(f, init);
  }
}

class Invoice {
  constructor(readonly id: string, readonly amount: number, readonly paid: boolean) {}
  isPaid(): boolean {
    return this.paid;
  }
}

const invoices = new List([
  new Invoice("INV-1", 120, true),
  new Invoice("INV-2", 80, false),
  new Invoice("INV-3", 230, true),
]);

// No method expressions: an arrow function calls the method.
const paid = invoices
  .filter((i) => i.isPaid())
  .map((i) => i.amount)
  .fold(0, (sum, n) => sum + n);
console.log("paid total:", paid);

const ids = invoices.map((i) => i.id);
console.log(`ids: ${JSON.stringify(ids.items)} (${ids.constructor.name})`);
