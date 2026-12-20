// One thread runs all four tasks, taking turns at each await: total++ never overlaps.
let total = 0;

async function work(): Promise<void> {
  for (let i = 0; i < 100_000; i++) {
    total++;
    if (i % 10_000 === 0) await Promise.resolve(); // let the others run
  }
}

async function main() {
  await Promise.all([work(), work(), work(), work()]);
  console.log("total:", total);
}

main();
