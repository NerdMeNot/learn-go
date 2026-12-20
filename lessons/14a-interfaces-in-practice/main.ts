// Structural, like Go's: anything with a matching write method fits.
interface LineWriter {
  write(s: string): unknown;
}

function report(w: LineWriter, items: string[]): void {
  items.forEach((item, i) => w.write(`${i + 1}. ${item}\n`));
}

const items = ["plug", "socket"];

// Node's stdout never mentions LineWriter, and fits.
report(process.stdout, items);

// An object literal fits too: only its shape is checked.
const parts: string[] = [];
report({ write: (s: string) => parts.push(s) }, items);
console.log(`the literal holds ${JSON.stringify(parts.join(""))}`);
