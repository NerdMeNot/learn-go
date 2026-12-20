const team = ["ana", "bo", "cy", "di"];
const rota = team.toSpliced(1, 1); // returns a new array (ES2023); splice would change team
console.log("rota:", rota);
console.log("team:", team);
