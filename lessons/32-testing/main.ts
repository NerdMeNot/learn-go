import { test } from "node:test";
import assert from "node:assert/strict";

function slug(title: string): string {
  return (title.toLowerCase().match(/[\p{L}\p{N}]+/gu) ?? []).join("-");
}

test("slug", async (t) => {
  const cases: [string, string, string][] = [
    ["simple", "Hello, World!", "hello-world"],
    ["extra spaces", "  Go   testing  ", "go-testing"],
    ["accents", "Café Crème", "café-crème"],
    ["empty", "", ""],
  ];
  for (const [name, given, want] of cases) {
    await t.test(name, () => assert.equal(slug(given), want));
  }
});
