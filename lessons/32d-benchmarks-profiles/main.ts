// Node has no benchmark runner built in; a timed loop stands in (tinybench and
// Benchmark.js are the usual libraries).
const text = "the quick brown fox jumps over the lazy dog\n".repeat(100);

function countFields(s: string): number {
  return s.split(/\s+/).filter((w) => w !== "").length;
}

function countWords(s: string): number {
  let n = 0;
  let inWord = false;
  for (const ch of s) {
    const space = ch === " " || ch === "\n" || ch === "\t";
    if (!space && !inWord) n++;
    inWord = !space;
  }
  return n;
}

for (const f of [countFields, countWords]) {
  const runs = 20000;
  let sink = 0;
  const start = process.hrtime.bigint();
  for (let i = 0; i < runs; i++) sink += f(text);
  const ns = Number(process.hrtime.bigint() - start) / runs;
  console.log(`${f.name}: ${ns.toFixed(0)} ns per call (${runs} runs, sink ${sink})`);
}
