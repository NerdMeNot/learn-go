function greet(name: string): string {
  return "Hello, " + name + "!";
}

function divide(a: number, b: number): [number, number] {
  return [Math.trunc(a / b), a % b];
}

function main(): void {
  console.log(greet("Ada"));

  let total = 0;
  for (let n = 1; n <= 4; n++) {
    total += n;
  }
  console.log("total:", total);

  const [q, r] = divide(17, 5);
  console.log(`17 / 5 = ${q} remainder ${r}`);

  const names = ["Ada", "Grace"];
  names.forEach((name, i) => {
    if (i > 0) {
      console.log("then", name);
    } else {
      console.log("first", name);
    }
  });
}

main();
