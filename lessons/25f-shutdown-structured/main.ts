// One thread: the worker is an async loop; an AbortController carries the stop.
const stop = new AbortController();
process.on("SIGTERM", () => stop.abort(new Error("SIGTERM"))); // replaces the default (exit)

const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));
const jobs = [1, 2, 3];

async function worker(signal: AbortSignal) { // finishes the job in hand, then stops
  for (;;) {
    const n = jobs.shift();
    if (n === undefined) {
      if (signal.aborted) { console.log("worker: stopping"); return; }
      await sleep(10);
      continue;
    }
    await sleep(50); // the job
    console.log("worker: finished job", n);
  }
}

async function main() {
  const done = worker(stop.signal);
  process.kill(process.pid, "SIGTERM"); // what Kubernetes or Ctrl-C would do
  await done; // main owns the worker: it waits for it
  console.log("main: cause:", stop.signal.reason.message);
  console.log("main: clean exit");
}

main();
