let line = "";
for (let i = 0; i < 3; i++) {
  line += i + " ";
}
console.log(line);

let n = 1;
while (n < 100) {
  n *= 3;
}
console.log("n:", n);

["go", "is", "fun"].forEach((word, i) => console.log(i, word));

const size = "gopher".length; // no declaration inside an if
if (size > 5) {
  console.log("long word:", size);
}

for (const day of ["sat", "mon"]) {
  switch (day) {
    case "sat":
    case "sun": // an empty case falls through to the next
      console.log(day, "weekend");
      break; // without it, the next case would run too
    default:
      console.log(day, "weekday");
  }
}
