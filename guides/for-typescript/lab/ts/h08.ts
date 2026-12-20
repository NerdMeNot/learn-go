// Four async tasks update one counter. JavaScript runs one piece of code at a time.
let count = 0;

async function work() {
  for (let i = 0; i < 100_000; i++) {
    count++;
    if (i % 1000 === 0) await Promise.resolve(); // let the other tasks run
  }
}

await Promise.all([work(), work(), work(), work()]);
console.log(count);
