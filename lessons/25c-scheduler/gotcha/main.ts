// Node runs JavaScript on one thread; two async workers take turns at each await.
let counter = 0;

async function work(): Promise<void> {
  for (let i = 0; i < 1_000_000; i++) {
    counter++;
    if (i % 1000 === 0) await Promise.resolve(); // let the other worker run
  }
}

async function main(): Promise<void> {
  await Promise.all([work(), work()]);
  console.log("counter:", counter);
}

main();
