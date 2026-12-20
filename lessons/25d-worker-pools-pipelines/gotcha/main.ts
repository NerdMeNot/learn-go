// Async workers push into an array: there is no bounded queue to fill up.
async function main() {
  const jobs = Array.from({ length: 10 }, (_, i) => i + 1);
  const results: number[] = [];
  const worker = async () => {
    for (let n = jobs.shift(); n !== undefined; n = jobs.shift()) {
      results.push(n * n);
      await Promise.resolve();
    }
  };
  await Promise.all([worker(), worker(), worker()]); // wait for the workers...
  console.log("sum of squares:", results.reduce((a, b) => a + b, 0)); // ...then add up
}

main();
