// A number cannot be given methods of its own; a small class wraps it.
class Celsius {
  constructor(readonly degrees: number) {}
  fahrenheit(): number {
    return (this.degrees * 9) / 5 + 32;
  }
}

class Counter {
  n = 0;
  constructor(readonly name: string) {}
  describe(): string {
    return `${this.name}=${this.n}`;
  }
  add(k: number): void {
    this.n += k; // this is always a reference to the object
  }
}

const boiling = new Celsius(100);
console.log("boiling:", boiling.fahrenheit());

const c = new Counter("visits");
c.add(2);
c.add(3);
console.log("counter:", c.describe());
