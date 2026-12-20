class Server {
  // A default parameter value; `private readonly` declares and sets the field.
  constructor(
    private readonly addr: string,
    private readonly timeoutMs: number = 30_000,
  ) {
    if (addr === "") throw new RangeError("server: empty address");
  }

  describe(): string {
    return `${this.addr} ${this.timeoutMs / 1000}s`;
  }
}

const s = new Server("localhost:8080");
console.log("server:", s.describe());

try {
  new Server("", 5_000);
} catch (e) {
  console.log("error:", (e as Error).message);
}

const parts: string[] = []; // an array literal: no constructor call needed
parts.push("made by a literal, ");
parts.push("ready");
console.log(parts.join(""));
