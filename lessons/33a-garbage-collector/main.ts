import * as v8 from "node:v8";

// V8's heap is split into spaces; new objects start in the young generation.
const spaces = v8.getHeapSpaceStatistics().map((s) => s.space_name);
console.log("young generation:", spaces.includes("new_space"));
console.log("old generation:", spaces.includes("old_space"));
