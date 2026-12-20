let count: number = 0;
const name = "Ada";
const city = "London";

let [x, y] = [1, 2];
[x, y] = [y, x];

count = count + 1;
console.log("count:", count);
console.log("name:", name, "city:", city);
console.log("x:", x, "y:", y);
