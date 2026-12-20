// Parse a number from input, and report the failure.
for (const s of ["42", "forty-two"]) {
  const n = Number(s);
  if (Number.isNaN(n)) {
    console.log(`"${s}": failed: NaN`);
    continue;
  }
  console.log(`"${s}": got ${n}`);
}

// JSON.parse is a parser that throws.
try {
  JSON.parse("{port: 8080}");
} catch (e) {
  console.log(`JSON.parse threw: ${e instanceof Error ? e.message : e}`);
}
