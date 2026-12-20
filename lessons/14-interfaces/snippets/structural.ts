// TypeScript compares types by their shape: Temp never names Stringer.
interface Stringer {
  toText(): string;
}

class Temp {
  constructor(readonly degrees: number) {}
  toText(): string {
    return `${this.degrees.toFixed(1)}°C`;
  }
}

function show(s: Stringer): void {
  console.log("shown:", s.toText());
}

show(new Temp(21.5));
