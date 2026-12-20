import { readFileSync } from "node:fs";

function loadConfig(path: string): Buffer {
  try {
    return readFileSync(path);
  } catch (e) {
    throw new Error("load config", { cause: e });
  }
}

try {
  const data = loadConfig("app.json");
  console.log("config:", data.length, "bytes");
} catch (e) {
  const cause = e instanceof Error ? (e.cause as NodeJS.ErrnoException) : undefined;
  if (cause?.code === "ENOENT") console.log("no config file, using defaults");
  else console.log("giving up:", e);
}
