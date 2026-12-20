// JavaScript objects have no layout you control; typed arrays do. A "struct of
// arrays" is how JS code packs records: one typed array per field.
const n = 1_000_000;
const ids = new BigInt64Array(n); // 8 bytes each
const flags = new Uint8Array(n); // active and admin packed as two bits
console.log("bytes per record, packed by hand:", (ids.byteLength + flags.byteLength) / n);
