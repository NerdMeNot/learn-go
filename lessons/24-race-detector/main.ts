// JavaScript runs one thread per event loop: four async tasks take turns,
// so no lock is needed (Worker threads would need SharedArrayBuffer and Atomics).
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
