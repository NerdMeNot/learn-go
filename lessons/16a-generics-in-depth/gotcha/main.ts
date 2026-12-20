interface Setter {
  set(s: string): void;
}

class Celsius implements Setter {
  value = 0;
  set(s: string): void {
    this.value = parseFloat(s);
  }
}

// T is erased when TypeScript compiles, so there is nothing to construct.
function parseAll<T extends Setter>(xs: string[]): T[] {
  const out = xs.map(() => new T());
  out.forEach((o, i) => o.set(xs[i]));
  return out;
}

console.log(parseAll<Celsius>(["21.5", "19"]).map((c) => c.value));
