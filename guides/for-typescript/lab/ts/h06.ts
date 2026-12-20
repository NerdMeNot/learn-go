// Objects are passed and assigned by reference.
interface User { name: string; age: number }

const ana: User = { name: "ana", age: 30 };
const other = ana;
other.age = 99;
console.log(ana.age, other.age);

const team = [{ ...ana, age: 30 }];
for (const u of team) {
  u.age++;
}
console.log(team[0].age);
