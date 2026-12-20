type User = { name: string; active: boolean };

const users: User[] = [
  { name: "ana", active: false },
  { name: "bo", active: false },
];
for (const u of users) {
  u.active = true;
}
console.log(users);
