function* numbers(): Generator<number> {
  try {
    for (let i = 1; i <= 3; i++) {
      console.log("generator: yielding", i);
      yield i;
    }
  } finally {
    console.log("generator: cleanup");
  }
}

const g = numbers();
for (const n of g) {
  console.log("loop got", n);
  if (n === 2) break;
}
console.log("after the loop");
console.log("second loop over the same generator:");
for (const n of g) {
  console.log("loop got", n);
  if (n === 1) break;
}
console.log("end of program");
