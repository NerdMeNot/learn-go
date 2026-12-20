const body = '{"name": "Ana", "age": 30}';
const data = JSON.parse(body) as Record<string, unknown>;

const name = data["name"] as string;
const age = data["age"] as number; // a cast the compiler trusts; nothing is checked
console.log(name, "next year:", age + 1);
