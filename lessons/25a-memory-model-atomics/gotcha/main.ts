// Async handlers share one thread. Nothing can run between the check and the
// increment, because there is no await between them.
class Limiter {
  private used = 0;
  constructor(private limit: number) {}

  allow(): boolean {
    if (this.used < this.limit) {
      this.used++;
      return true;
    }
    return false;
  }
}

async function main() {
  let over = 0;
  for (let round = 0; round < 1000; round++) {
    const limiter = new Limiter(100);
    let admitted = 0;
    const handler = async () => {
      for (let i = 0; i < 100; i++) {
        if (limiter.allow()) admitted++;
        await null; // let the other handlers take a turn
      }
    };
    await Promise.all([handler(), handler(), handler(), handler()]);
    if (admitted > 100) over++;
  }
  console.log("rounds that let in more than 100 requests:", over, "of 1000");
}

main();
