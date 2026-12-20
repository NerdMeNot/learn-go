import { readFileSync } from "node:fs";

const text = readFileSync("config.txt", "utf8").trim();
const port = parseInt(text.replace(/^port=/, ""), 10);
console.log("starting server on port", port);
