class OutOfRange extends Error {}

function parsePort(s: string): number {
  const n = Number(s);
  if (!Number.isInteger(n)) {
    throw new Error(`parse port "${s}": not a whole number`);
  }
  if (n < 1 || n > 65535) {
    throw new OutOfRange(`parse port "${s}": port out of range`);
  }
  return n;
}

for (const s of ["8080", "eighty", "70000"]) {
  try {
    console.log("port:", parsePort(s));
  } catch (e) {
    if (e instanceof OutOfRange) console.log("out of range:", e.message);
    else if (e instanceof Error) console.log("error:", e.message);
  }
}
