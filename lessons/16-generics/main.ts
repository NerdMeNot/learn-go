function largest<T extends number | string>(xs: T[]): T {
  let best = xs[0];
  for (const x of xs.slice(1)) {
    if (x > best) best = x;
  }
  return best;
}

class Stack<T> {
  private items: T[] = [];
  push(x: T): void {
    this.items.push(x);
  }
  pop(): T | undefined {
    return this.items.pop();
  }
}

console.log("largest int:", largest([3, 9, 4]));
console.log("largest string:", largest(["pear", "apple", "fig"]));

const s = new Stack<string>();
s.push("a");
s.push("b");
console.log("pop:", s.pop());
s.pop();
console.log("pop on empty:", s.pop());
