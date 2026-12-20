import { test } from "node:test";
import assert from "node:assert/strict";
import { add } from "./calc.js";

test("add", () => {
  assert.equal(add(1, 2), 3);
  assert.equal(add(-1, 1), 0);
});
