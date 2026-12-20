class Inventory {
  counts: Map<string, number>; // declared, never made
}

const inv = new Inventory();
console.log("apples:", inv.counts.get("apple") ?? 0);
inv.counts.set("apple", 3);
console.log("apples:", inv.counts.get("apple"));
