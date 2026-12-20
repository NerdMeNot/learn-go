interface Plan {
  name: string;
  days: number;
}

const p: Plan = { name: "monthly", days: 30 };
const ms = p.days * 24 * 60 * 60 * 1000;
console.log("trial length in ms:", ms);
