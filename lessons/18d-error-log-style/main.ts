import { readFileSync } from "node:fs";

// No logger in the standard library: one JSON object per line is the usual shape.
function log(level: string, msg: string, attrs: Record<string, unknown>): void {
  console.log(JSON.stringify({ level, msg, ...attrs }));
}

function loadConfig(path: string): Buffer {
  try {
    return readFileSync(path);
  } catch (e) {
    throw new Error("load config", { cause: e });
  }
}

let data: Buffer;
try {
  data = loadConfig("app.json");
} catch (e) {
  const cause = (e as Error).cause as NodeJS.ErrnoException;
  if (cause?.code !== "ENOENT") throw e;
  log("WARN", "using default config", { err: `${(e as Error).message}: ${cause.message}` });
  data = Buffer.from("{}");
}
log("INFO", "started", { config_bytes: data.length, port: 8080 });
