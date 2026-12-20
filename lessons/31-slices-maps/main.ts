type Player = { name: string; score: number };

const players: Player[] = [
  { name: "cy", score: 70 }, { name: "ana", score: 90 },
  { name: "bo", score: 70 }, { name: "di", score: 85 },
];
// Highest score first; equal scores by name.
players.sort((a, b) => b.score - a.score || a.name.localeCompare(b.name));
console.log("ranked:", players.map(p => `${p.name}:${p.score}`).join(" "));

const scores = [70, 90, 70, 85];
scores.sort((a, b) => a - b); // without a comparator, sort compares as strings
console.log("sorted:", scores);
// No binary search in the standard library; indexOf scans.
console.log("85 at index", scores.indexOf(85));
console.log("has 100?", scores.includes(100));
console.log("min, max:", Math.min(...scores), Math.max(...scores));
console.log("unique:", [...new Set(scores)]);

const ages: Record<string, number> = { cy: 41, ana: 30, bo: 25 };
console.log("keys:", Object.keys(ages).sort());
