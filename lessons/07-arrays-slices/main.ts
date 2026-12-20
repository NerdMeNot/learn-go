const week: number[] = new Array(7).fill(0); // arrays in JavaScript always grow
week[0] = 3;
console.log(`week: [${week.join(", ")}] len: ${week.length}`);

const scores: number[] = [90, 85, 77];
scores.push(60);
console.log(`scores: [${scores.join(", ")}] len: ${scores.length}`);
console.log(`first two: [${scores.slice(0, 2).join(", ")}]`);
console.log("last:", scores[scores.length - 1]);

let total = 0;
for (const s of scores) {
  total += s;
}
console.log("total:", total);
