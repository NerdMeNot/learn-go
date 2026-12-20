import * as fs from "node:fs";
import * as readline from "node:readline";

fs.writeFileSync("app.log", "start\n" + "x".repeat(100_000) + "\nend\n");

async function main() {
  let lines = 0;
  for await (const _ of readline.createInterface({ input: fs.createReadStream("app.log") })) {
    lines++;
  }
  console.log("lines:", lines);
}

main();
