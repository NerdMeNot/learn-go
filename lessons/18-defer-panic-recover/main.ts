function process(name: string, data: Uint8Array): string | null {
  console.log("open", name);
  try {
    console.log("lock");
    try {
      const b = data[3];
      if (b === undefined) throw new RangeError("index 3 out of range");
      console.log("fourth byte:", b);
    } finally {
      console.log("unlock");
    }
  } catch (e) {
    return `process ${name}: caught: ${(e as Error).message}`;
  } finally {
    console.log("close", name);
  }
  return null;
}

const enc = new TextEncoder();
console.log("result:", process("good.gif", enc.encode("GIF89a")));
console.log("result:", process("bad.gif", enc.encode("GI")));
