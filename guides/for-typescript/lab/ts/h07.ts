// slice() copies, so the new array is separate.
const a = [1, 2, 3];
const b = a.slice(0, 2);
b.push(99);
console.log("a:", a);
console.log("b:", b);
