import assert from "node:assert/strict";

function words(s: string): string[] {
  return s.split(/\s+/).filter(w => w !== "").map(w => w.toLowerCase());
}

for (const [given, want] of [["Go Test", ["go", "test"]], ["", []]] as [string, string[]][]) {
  const got = words(given);
  let same = true;
  try { assert.deepEqual(got, want); } catch { same = false; }
  console.log(`words(${JSON.stringify(given)}) = ${JSON.stringify(got)}, want ${JSON.stringify(want)}: same? ${same}`);
}
