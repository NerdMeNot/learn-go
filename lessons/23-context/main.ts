// fetchIt stands in for a slow call. It gives up when the signal aborts.
function fetchIt(signal: AbortSignal, name: string, took: number): Promise<string> {
  return new Promise((resolve, reject) => {
    if (signal.aborted) return reject(signal.reason);
    const t = setTimeout(() => resolve(`${name}: done`), took);
    signal.addEventListener("abort", () => {
      clearTimeout(t);
      reject(signal.reason);
    }, { once: true });
  });
}

async function main() {
  // One deadline, 100ms from now, for everything that gets this signal.
  const signal = AbortSignal.timeout(100);
  for (const [name, took] of [["fast", 10], ["slow", 500]] as const) {
    try {
      console.log(await fetchIt(signal, name, took));
    } catch (e) {
      console.log(`${name}: ${(e as Error).name}`);
    }
  }
}

main();
