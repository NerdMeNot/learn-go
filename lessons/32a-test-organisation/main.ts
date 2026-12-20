import { test } from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

function loadConfig(path: string): Record<string, string> {
  const cfg: Record<string, string> = {};
  for (const raw of readFileSync(path, "utf8").split("\n")) {
    const line = raw.trim();
    if (line === "" || line.startsWith("#")) continue;
    const i = line.indexOf("=");
    if (i < 0) throw new Error(`${path}: no = in ${line}`);
    cfg[line.slice(0, i).trim()] = line.slice(i + 1).trim();
  }
  return cfg;
}

test("loads a config", (t) => {
  const dir = mkdtempSync(join(tmpdir(), "app-"));
  t.after(() => rmSync(dir, { recursive: true })); // like t.Cleanup
  const path = join(dir, "app.conf");
  writeFileSync(path, "# shop settings\nport = 8080\nname = shop\n");
  assert.deepEqual(loadConfig(path), { port: "8080", name: "shop" });
});

test("missing file", () => {
  assert.throws(() => loadConfig(join(tmpdir(), "no-such-dir", "missing.conf")), { code: "ENOENT" });
});
