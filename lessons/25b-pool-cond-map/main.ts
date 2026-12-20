// One thread: a waiting producer or consumer is a pending promise, and "signal"
// means resolving the first one. No lock is needed, because nothing runs in between.
class Queue {
  items: number[] = [];
  private waitingPut: (() => void)[] = [];
  private waitingGet: (() => void)[] = [];
  constructor(private limit: number) {}

  async put(item: number): Promise<void> {
    while (this.items.length === this.limit) {
      await new Promise<void>(wake => this.waitingPut.push(wake));
    }
    this.items.push(item);
    this.waitingGet.shift()?.();
  }

  async get(): Promise<number> {
    while (this.items.length === 0) {
      await new Promise<void>(wake => this.waitingGet.push(wake));
    }
    const item = this.items.shift()!;
    this.waitingPut.shift()?.();
    return item;
  }
}

async function main() {
  const q = new Queue(2);
  const sums = [0, 0];
  const producer = async (p: number) => { for (let i = 0; i < 50; i++) await q.put(p * 100 + i); };
  const consumer = async (c: number) => { for (let i = 0; i < 50; i++) sums[c] += await q.get(); };
  await Promise.all([producer(0), producer(1), consumer(0), consumer(1)]);
  console.log("total of the 100 items:", sums[0] + sums[1]);
  console.log("left in the queue:", q.items.length);
}

main();
