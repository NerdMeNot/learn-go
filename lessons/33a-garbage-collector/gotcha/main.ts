import { readFileSync } from "node:fs";

const rssMB = () => Number(readFileSync("/proc/self/statm", "utf8").split(" ")[1]) * 4096 >> 20;
const size = (mb: number) => (mb < 50 ? "under 50 MB" : "150 MB or more");

let cache: Uint8Array[] | null = [];
for (let i = 0; i < 200_000; i++) cache.push(new Uint8Array(1024).fill(i % 256)); // a 200 MB spike
console.log("during the spike, RSS:", size(rssMB()));
cache = null; // garbage now; V8 frees it at its next collection
console.log("after dropping it, RSS:", size(rssMB()));
