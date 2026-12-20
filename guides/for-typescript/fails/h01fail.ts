// Reading the property straight off a User | undefined does not compile.
interface User { name: string }

function find(id: number): User | undefined {
  return id === 1 ? { name: "ana" } : undefined;
}

const u = find(2);
console.log("hello,", u.name);
