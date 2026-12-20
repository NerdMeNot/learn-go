// Worker threads share no objects, only SharedArrayBuffer memory, and Atomics is how
// they change it safely: Atomics.add, and Atomics.compareExchange for the maximum.
import { Worker, isMainThread, workerData } from "node:worker_threads";

const REQUESTS = 0, SLOWEST = 1;

function observe(stats: Int32Array, ms: number): void {
  Atomics.add(stats, REQUESTS, 1);
  for (;;) {
    const old = Atomics.load(stats, SLOWEST);
    if (ms <= old || Atomics.compareExchange(stats, SLOWEST, old, ms) === old) return;
  }
}

if (isMainThread) {
  const shared = new SharedArrayBuffer(2 * Int32Array.BYTES_PER_ELEMENT);
  const workers = [0, 1, 2, 3].map(w => new Worker(__filename, { workerData: { shared, w } }));
  Promise.all(workers.map(wk => new Promise(done => wk.on("exit", done)))).then(() => {
    const stats = new Int32Array(shared);
    console.log("requests:", Atomics.load(stats, REQUESTS));
    console.log("slowest:", Atomics.load(stats, SLOWEST), "ms");
  });
} else {
  const { shared, w } = workerData as { shared: SharedArrayBuffer; w: number };
  const stats = new Int32Array(shared);
  for (let i = 0; i < 1000; i++) observe(stats, (i * 7 + w * 13) % 997); // made-up latencies
}
