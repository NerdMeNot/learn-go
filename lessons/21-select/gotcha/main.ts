let running = 0;

function search(query: string): Promise<string> {
  running++;
  return new Promise((resolve) =>
    setTimeout(() => {
      running--;
      resolve("results for " + query);
    }, 200), // a slow backend
  );
}

async function searchWithTimeout(query: string, limit: number): Promise<string | Error> {
  const timeout = new Promise<Error>((resolve) =>
    setTimeout(() => resolve(new Error("search timed out")), limit),
  );
  return Promise.race([search(query), timeout]);
}

async function main() {
  for (const q of ["go", "select", "timeout"]) {
    const r = await searchWithTimeout(q, 50);
    console.log(`${q}: ${r instanceof Error ? r.message : r}`);
  }
  await new Promise((r) => setTimeout(r, 1000)); // long after every search has finished
  console.log("searches still running a second later:", running);
}

main();
