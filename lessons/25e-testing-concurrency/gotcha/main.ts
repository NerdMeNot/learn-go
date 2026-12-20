// A leak check: count the running watchers, start one, abort it, count again.
let running = 0;

async function watch(signal: AbortSignal): Promise<void> {
  running++;
  try {
    while (!signal.aborted) {
      await new Promise<void>((resolve) => signal.addEventListener("abort", () => resolve(), { once: true }));
    }
  } finally {
    running--;
  }
}

const before = running;
const ctl = new AbortController();
watch(ctl.signal);
ctl.abort(); // the watcher returns: nothing leaks
console.log("leaked watchers:", running - before);
