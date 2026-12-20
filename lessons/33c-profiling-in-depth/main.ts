// Node's inspector module drives V8's sampling CPU profiler from inside the program
// (`node --cpu-prof` does the same from the command line).
import { Session } from "node:inspector/promises";

function isPrime(n: number): boolean {
  for (let d = 2; d * d <= n; d++) if (n % d === 0) return false;
  return n >= 2;
}

function countPrimes(limit: number): number {
  let count = 0;
  for (let n = 0; n < limit; n++) if (isPrime(n)) count++;
  return count;
}

async function main() {
  const session = new Session();
  session.connect();
  await session.post("Profiler.enable");
  await session.post("Profiler.start");
  const primes = countPrimes(6_000_000);
  const { profile } = await session.post("Profiler.stop");
  console.log("primes below 6,000,000:", primes);

  const hits = new Map<string, number>(); // samples per function, the function itself only
  for (const node of profile.nodes) {
    const name = node.callFrame.functionName || "(anonymous)";
    hits.set(name, (hits.get(name) ?? 0) + (node.hitCount ?? 0));
  }
  const total = [...hits.values()].reduce((a, b) => a + b, 0);
  const [name, n] = [...hits].sort((a, b) => b[1] - a[1])[0];
  console.log("hottest function:", name);
  console.log("more than 80% of the samples:", n / total > 0.8);
}

main();
