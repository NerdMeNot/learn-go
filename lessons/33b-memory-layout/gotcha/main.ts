function load(i: number): Buffer {
  return Buffer.alloc(1 << 20, i % 256); // a 1 MiB file, read whole
}

function header(i: number): Buffer {
  return load(i).subarray(0, 64); // a view: no copy, and it keeps the whole buffer
}

const headers = Array.from({ length: 100 }, (_, i) => header(i));
const mb = process.memoryUsage().arrayBuffers >> 20; // buffers still alive, in MB
console.log("headers kept:", headers.length, "x", headers[0].length, "bytes");
console.log("buffer memory still held, 100 MB or more:", mb >= 100);
