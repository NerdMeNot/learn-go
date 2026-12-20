// A module's top level runs once, from top to bottom, when it is first imported.
// base has to come first: using a const before its line is a ReferenceError.
function trace(name: string, v: number): number {
  console.log("set", name, "=", v);
  return v;
}

const base = trace("base", 21);
const total = trace("total", base * 2);

// Top-level code plays the part of Go's init.
console.log("init: total is", total);

function main(): void {
  console.log("main: total is", total);
}

main();
