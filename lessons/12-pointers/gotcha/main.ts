type User = { name: string; age: number };

function find(users: User[], name: string): User | undefined {
  return users.find((u) => u.name === name);
}

const users: User[] = [
  { name: "ana", age: 30 },
  { name: "bo", age: 25 },
];
console.log("ana is", find(users, "ana").age);
console.log("cy is", find(users, "cy").age);
