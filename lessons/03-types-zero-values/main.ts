let count: number | undefined; // declared without a value: undefined
let label: string | undefined;
console.log(`count=${count} label=${label}`);

const n = 7;
const half = n / 2; // one number type: no conversion
console.log("half:", half);
console.log("back to int:", Math.trunc(half));
console.log("as text:", String(n) + " items");
