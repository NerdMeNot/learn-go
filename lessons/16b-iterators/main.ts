function* fib(): Generator<number> {
  let [a, b] = [0, 1];
  while (true) {
    yield a;
    [a, b] = [b, a + b];
  }
}

const small: number[] = [];
for (const n of fib()) {
  if (n > 50) break;
  small.push(n);
}
console.log(`under 50: [${small.join(", ")}]`);

const steps = ["mix", "bake", "eat"];
for (const [i, s] of [...steps.entries()].reverse()) {
  console.log("undo", i, s);
}
