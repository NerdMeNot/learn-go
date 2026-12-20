import { test, mock } from "node:test";
import assert from "node:assert/strict";

function expiresIn(ms: number): () => boolean {
  const end = Date.now() + ms;
  return () => Date.now() >= end;
}

test("fake Date with mock.timers", () => {
  mock.timers.enable({ apis: ["Date"], now: 0 }); // Date.now() is now under the test's control
  const expired = expiresIn(60_000);
  assert.equal(expired(), false);
  mock.timers.tick(60_000);
  assert.equal(expired(), true);
  mock.timers.reset();
});
