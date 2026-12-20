function fetchFrom(mirror: string, delay: number): Promise<string> {
  return new Promise((resolve) => setTimeout(() => resolve(mirror), delay));
}

function timeout(ms: number): Promise<null> {
  return new Promise((resolve) => setTimeout(() => resolve(null), ms));
}

async function main() {
  const a = fetchFrom("mirror-a", 300);
  const b = fetchFrom("mirror-b", 30);
  const first = await Promise.race([a, b, timeout(150)]);
  console.log(first ? `first answer: ${first}` : "no answer in 150ms");

  const c = await Promise.race([fetchFrom("mirror-c", 500), timeout(150)]);
  console.log(c ? `answer: ${c}` : "mirror-c: no answer in 150ms");
}

main();
