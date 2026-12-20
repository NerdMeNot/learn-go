// No pointers: a function cannot change a caller's number, so return it,
// or pass an object whose field the function changes.
function double(box: { n: number }): void {
  box.n *= 2;
}

const x = { n: 21 };
console.log("x:", x.n);
x.n = 22;
console.log("x after x.n = 22:", x.n);

double(x);
console.log("x after double(x):", x.n);

const none: { n: number } | null = null;
console.log("none === null:", none === null);
