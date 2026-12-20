function scale(...scores: number[]): number[] {
  const top = Math.max(...scores);
  scores.forEach((s, i) => {
    scores[i] = Math.trunc((s * 100) / top);
  });
  return scores;
}

const raw = [30, 45, 60];
const pct = scale(...raw);
console.log("pct:", pct);
console.log("raw:", raw);
