// Any value with the right shape fits the type: Vec is accepted as a Point.
interface Point { x: number; y: number }
class Vec { constructor(public x: number, public y: number) {} }

function dist(p: Point) { return Math.hypot(p.x, p.y); }

console.log(dist(new Vec(3, 4)));
console.log(dist({ x: 6, y: 8 }));
