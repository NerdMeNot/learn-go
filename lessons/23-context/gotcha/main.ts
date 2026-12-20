const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

// process takes a signal, as a function that does slow work should.
async function process(signal: AbortSignal, jobs: string[]): Promise<void> {
  for (const _job of jobs) {
    await sleep(50); // the work for one job
  }
}

async function main() {
  const signal = AbortSignal.timeout(100);
  const start = performance.now();
  let err: string | null = null;
  try {
    await process(signal, new Array(10).fill(""));
  } catch (e) {
    err = (e as Error).name;
  }
  console.log("err:", err);
  console.log("stopped near the 100ms deadline:", performance.now() - start < 200);
}

main();
