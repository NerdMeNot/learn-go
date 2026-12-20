const pool: Buffer[] = []; // spare buffers

function greeting(name: string): Buffer {
  const buf = pool.pop() ?? Buffer.alloc(64);
  const n = buf.write(`hello, ${name}`);
  pool.push(buf); // back in the pool...
  return buf.subarray(0, n); // ...and a view of its bytes, without a copy
}

const first = greeting("ana");
const second = greeting("bo");
console.log(first.toString());
console.log(second.toString());
