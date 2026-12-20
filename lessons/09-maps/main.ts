const ages = new Map<string, number>([["ana", 30], ["bo", 25]]);
ages.set("cy", 41);

console.log("ana:", ages.get("ana"));
console.log("zed:", ages.get("zed") ?? 0); // get gives undefined for a missing key

console.log("zed there?", ages.has("zed"), ages.get("zed") ?? 0);

ages.delete("bo");
console.log("len:", ages.size);

for (const name of [...ages.keys()].sort()) {
  console.log(name, ages.get(name));
}
