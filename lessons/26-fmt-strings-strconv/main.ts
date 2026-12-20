class Point {
  constructor(public x: number, public y: number) {}
}

const p = new Point(3, 4);
console.log(p, p.constructor.name);
console.log(`[${(3.14159).toFixed(1).padStart(5)}] [${"go".padEnd(5)}] [${String(42).padStart(5, "0")}] ${JSON.stringify("hi")}`);

const parts = "ana, 30 ,  Lisbon".split(",").map((s) => s.trim());
console.log(parts.length, parts.join("|"));

const age = Number.parseInt(parts[1], 10);
console.log("age:", age + 1, null);

// No error: parseInt gives NaN, and Number("thirty") is NaN too.
console.log("error:", Number.parseInt("thirty", 10));

console.log([0, 1, 2].map((i) => `${i};`).join(""));
