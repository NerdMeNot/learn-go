// JavaScript has no interning call, and no way to ask whether two strings are the same
// object: === compares contents. An interning table is a Map you write yourself.
const countries = ["Germany", "Netherlands", "United Kingdom"];
const n = 1_000_000;

const table = new Map<string, string>();
function intern(s: string): string {
  const seen = table.get(s);
  if (seen !== undefined) return seen;
  table.set(s, s);
  return s;
}

const interned: string[] = [];
for (let i = 0; i < n; i++) interned.push(intern(countries[i % 3].slice(0, 1) + countries[i % 3].slice(1)));
console.log("entries in the table:", table.size);
console.log("same country, ===:", interned[0] === interned[3]);
