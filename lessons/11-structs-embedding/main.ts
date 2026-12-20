type Point = { x: number; y: number };

const p: Point = { x: 1, y: 2 };
const q: Point = { ...p, x: 10 }; // a copy; q = p would share one object

console.log("p:", p);
console.log("q:", q);
// === would compare references, so compare the fields
const same = (a: Point, b: Point) => a.x === b.x && a.y === b.y;
console.log("same fields:", same(p, { x: 1, y: 2 }));
