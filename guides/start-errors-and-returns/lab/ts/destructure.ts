// divmod returns one value, an array, which you can keep or destructure.
function divmod(a: number, b: number): [number, number] {
  return [Math.floor(a / b), a % b];
}

const pair = divmod(7, 2);
console.log(pair, Array.isArray(pair));

const [q, r] = pair;
const [first, ...rest] = [1, 2, 3];
console.log(q, r, first, rest);
