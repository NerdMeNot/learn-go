// V8 decides what to inline while the program runs, as it optimises hot code. Its
// --trace-turbo-inlining flag prints each decision; a child process runs with it.
import { execFileSync } from "node:child_process";

class Point {
  constructor(public x: number, public y: number) {}
}

function newPoint(x: number, y: number): Point {
  return new Point(x, y);
}

function loop(n: number): number {
  let sum = 0;
  for (let i = 0; i < n; i++) {
    const p = newPoint(i, 2);
    sum += p.x + p.y;
  }
  return sum;
}

if (process.argv[2] === "child") {
  let total = 0;
  for (let i = 0; i < 200; i++) total += loop(100_000); // hot, so V8 optimises it
  console.log(total);
} else {
  const out = execFileSync(process.execPath, ["--trace-turbo-inlining", __filename, "child"]).toString();
  const decided = out.split("\n").some(l => /Inlining .*newPoint.* into .*loop/.test(l));
  console.log("V8 inlined newPoint into loop:", decided);
}
