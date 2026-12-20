class Point {
  constructor(public x: number, public y: number) {}
}

const newPoint = (x: number, y: number) => new Point(x, y);

let n = 7;
const kept: Point[] = []; // outlives every call

// Node has no counter of allocations; heapUsed is what is live now.
let before = process.memoryUsage().heapUsed;
for (let i = 0; i < 100_000; i++) {
  const p = newPoint(n, n); // used and dropped
  n = p.x + p.y - n;
}
console.log("heap grew by 1 MB or more:");
console.log("  used and dropped:", process.memoryUsage().heapUsed - before >= 1_000_000);

before = process.memoryUsage().heapUsed;
for (let i = 0; i < 100_000; i++) kept.push(newPoint(n, n));
console.log("  kept in an array:", process.memoryUsage().heapUsed - before >= 1_000_000);
