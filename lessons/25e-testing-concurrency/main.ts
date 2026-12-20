import { test, mock } from "node:test";
import assert from "node:assert/strict";

// Keeps each value for ttl milliseconds after it was set. Reads Date.now().
class Cache {
  private data = new Map<string, { value: string; expires: number }>();
  constructor(private ttl: number) {}
  set(key: string, value: string): void {
    this.data.set(key, { value, expires: Date.now() + this.ttl });
  }
  get(key: string): string | undefined {
    const e = this.data.get(key);
    return e && Date.now() <= e.expires ? e.value : undefined;
  }
}

test("cache expiry", () => {
  mock.timers.enable({ apis: ["Date"], now: 0 }); // node:test's fake clock
  const c = new Cache(10 * 60 * 1000);
  c.set("session", "ana");
  mock.timers.tick(10 * 60 * 1000);
  assert.equal(c.get("session"), "ana");
  mock.timers.tick(1);
  assert.equal(c.get("session"), undefined);
  mock.timers.reset();
});
