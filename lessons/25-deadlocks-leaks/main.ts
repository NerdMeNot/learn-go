// One thread: "workers" are async tasks taking jobs from a shared list.
async function main() {
  const jobs = [1, 2, 3, 4, 5];
  const squares: number[] = [];
  const worker = async () => {
    for (let n = jobs.shift(); n !== undefined; n = jobs.shift()) {
      squares.push(n * n);
      await Promise.resolve();
    }
  };
  await Promise.all([worker(), worker(), worker()]); // wait for all three
  squares.sort((a, b) => a - b);
  console.log("squares:", squares);
}

main();
