import * as fs from "node:fs";
import * as readline from "node:readline";

fs.writeFileSync("notes.txt", "buy milk\ncall ana\n\nfix bike\n");

const data = fs.readFileSync("notes.txt"); // the whole file at once
console.log(`${data.length} bytes, ${data.toString().split("\n").length - 1} lines`);

async function main() {
  const lines = readline.createInterface({ input: fs.createReadStream("notes.txt") }); // or a line at a time
  let n = 0;
  for await (const line of lines) {
    n++;
    if (line !== "") console.log(`${n}: ${line}`);
  }

  try {
    fs.readFileSync("missing.txt");
  } catch (e) {
    const err = e as NodeJS.ErrnoException;
    console.log(err.message);
    console.log("does not exist?", err.code === "ENOENT");
  }
}

main();
