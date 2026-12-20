class Sharder {
  constructor(private n: number) {
    if (n < 1) throw new RangeError("sharder: need at least one shard");
  }
  shard(key: number): number {
    return key % this.n;
  }
}

class Cache {
  sharder: Sharder; // declared, never given a Sharder
}

const s = new Sharder(4);
console.log("shard:", s.shard(10));
const c = new Cache();
console.log("shard:", c.sharder.shard(10));
