class Celsius {
  constructor(private value: number) {}
  toString(): string {
    return `${this}°C`;
  }
}

const t = new Celsius(21.5);
console.log("now: " + t);
