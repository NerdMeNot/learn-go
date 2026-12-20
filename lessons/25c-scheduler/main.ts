import { readFileSync } from "node:fs";
import { setTimeout as sleep } from "node:timers/promises";

function osThreads(): string {
  const line = readFileSync("/proc/self/status", "utf8").split("\n").find((l) => l.startsWith("Threads:"));
  return line ? line.split(/\s+/)[1] : "?";
}

async function main(): Promise<void> {
  const tasks = 1000;
  const start = performance.now();
  const all = Array.from({ length: tasks }, () => sleep(1000)); // waiting, not computing
  console.log("promises waiting:", tasks);
  console.log("OS threads:", osThreads());
  await Promise.all(all);
  console.log("all done in under 2s:", performance.now() - start < 2000);
}

main();
