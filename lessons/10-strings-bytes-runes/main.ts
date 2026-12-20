const s = "héllo, 世界";
console.log("bytes:", new TextEncoder().encode(s).length);
console.log("characters:", [...s].length); // s.length counts UTF-16 units
console.log("upper:", s.toUpperCase());
console.log("has 世界:", s.includes("世界"));

let i = 0;
for (const c of "hé世") { // i counts UTF-16 units
  console.log(`at ${i}: ${c}`);
  i += c.length;
}

const parts: string[] = [];
for (let n = 0; n < 3; n++) parts.push(`${n};`);
console.log("built:", parts.join(""));
