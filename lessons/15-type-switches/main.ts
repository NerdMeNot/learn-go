function describe(v: unknown): string {
  if (v === null || v === undefined) return "nothing";
  if (typeof v === "number" && Number.isInteger(v)) return `int ${v}, doubled ${v * 2}`;
  if (typeof v === "string") return `string "${v}", ${new TextEncoder().encode(v).length} bytes`;
  if (Array.isArray(v)) return `slice of ${v.length} ints`;
  return `something else: ${v}`;
}

for (const v of [42, "héllo", [1, 2, 3], null, 2.5]) {
  console.log(describe(v));
}

const v: unknown = "hi";
console.log("string?", typeof v === "string" ? v : "", typeof v === "string");
console.log("int?", typeof v === "number" ? v : 0, typeof v === "number");
