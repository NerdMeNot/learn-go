const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

async function saveReport(total: number) {
  await sleep(50); // stands in for slow work
  console.log("saved report: total", total);
}

const total = [3, 4, 5].reduce((a, b) => a + b, 0);
saveReport(total); // save in the background (the promise is not awaited)
console.log("total:", total);
