// No built-in limit for promises: a small helper keeps at most `limit` running.
async function parallelMap<T, U>(items: T[], limit: number, f: (x: T) => Promise<U>): Promise<U[]> {
  const out: U[] = new Array(items.length);
  let next = 0;
  const worker = async () => {
    while (next < items.length) {
      const i = next++;
      out[i] = await f(items[i]);
    }
  };
  await Promise.all(Array.from({ length: limit }, worker));
  return out;
}

let running = 0;
let most = 0;
const shout = async (word: string) => {
  running++;
  most = Math.max(most, running);
  await new Promise((r) => setTimeout(r, word.length * 10)); // the slow part
  running--;
  return word.toUpperCase();
};

async function main() {
  const words = ["pipelines", "go", "worker", "fan", "out", "in"];
  console.log(await parallelMap(words, 3, shout));
  console.log("calls at once, at most:", most);
}

main();
