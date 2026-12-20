function atoi(s: string): [number, Error | null] {
  const n = Number(s);
  if (s.trim() === "" || !Number.isInteger(n)) {
    return [0, new Error(`not a number: "${s}"`)];
  }
  return [n, null];
}

function sum(fields: string[]): [number, Error | null] {
  let total = 0;
  let err: Error | null = null;
  for (const f of fields) {
    const [n, err] = atoi(f); // a new err, for this loop body only
    if (err !== null) {
      break;
    }
    total += n;
  }
  return [total, err];
}

const [total, err] = sum(["10", "20", "x", "5"]);
console.log("total:", total);
console.log("err:", err === null ? null : err.message);
