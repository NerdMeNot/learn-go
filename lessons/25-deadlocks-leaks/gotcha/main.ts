async function query(replica: string): Promise<string> {
  return "result from " + replica;
}

// The other promises still settle; nothing waits for anyone to read them.
async function first(replicas: string[]): Promise<string> {
  return Promise.race(replicas.map(query));
}

async function main() {
  for (let i = 0; i < 5; i++) await first(["a", "b", "c"]);
  console.log("done: nothing is left waiting");
}

main();
