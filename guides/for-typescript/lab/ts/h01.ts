// "Maybe no user" is User | undefined, and ?. and ?? handle it.
interface User { name: string }

function find(id: number): User | undefined {
  return id === 1 ? { name: "ana" } : undefined;
}

const u = find(2);
console.log("hello,", u?.name ?? "nobody");
