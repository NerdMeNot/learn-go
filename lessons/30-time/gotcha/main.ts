function stamp(t: Date): string {
  return t.toISOString().slice(0, 19).replace("T", " ");
}

const opened = new Date(Date.UTC(2026, 10, 28, 9, 15));
const closed = new Date(Date.UTC(2026, 10, 28, 15, 30));
console.log("opened:", stamp(opened));
console.log("closed:", stamp(closed));
