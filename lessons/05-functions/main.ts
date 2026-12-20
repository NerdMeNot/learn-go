function divmod(a: number, b: number): [number, number] {
  return [Math.trunc(a / b), a % b]; // a tuple type: an array underneath
}

function sum(...nums: number[]): number {
  return nums.reduce((t, n) => t + n, 0);
}

function counter(): () => number {
  let count = 0;
  return () => ++count;
}

const [q, r] = divmod(17, 5);
console.log("17 / 5:", q, "remainder", r);

console.log("sum:", sum(1, 2, 3), sum());
const nums = [4, 5, 6];
console.log("sum of a slice:", sum(...nums));

const shout = (s: string) => s.toUpperCase(); // a function is a value
console.log("shout:", shout("go"));

const next = counter();
next();
next();
console.log("count:", next());
