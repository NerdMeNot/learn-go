interface User {
  name: string;
  age: number;
  email?: string;
  tags: string[];
}

const body = '{"name": "Ana", "age": 30, "tags": ["admin", "dev"]}';

const u = JSON.parse(body) as User; // `as` is not checked at run time
console.log("decoded:", u);
console.log("next year:", u.age + 1);

u.age++;
console.log("encoded:", JSON.stringify(u));
