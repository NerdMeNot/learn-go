// JavaScript runs your code on one thread: async functions take turns at each
// await, so a plain Map needs no lock. (Worker threads share no objects, only
// messages and SharedArrayBuffer memory.)
class Visits {
  private byPage = new Map<string, number>();

  record(page: string): void {
    this.byPage.set(page, (this.byPage.get(page) ?? 0) + 1);
  }

  count(page: string): number {
    return this.byPage.get(page) ?? 0;
  }
}

const visits = new Visits();

async function worker() {
  for (let i = 0; i < 1000; i++) {
    visits.record("/home");
    if (i % 2 === 0) visits.record("/about");
    await null; // let the other workers take a turn
  }
}

Promise.all([worker(), worker(), worker(), worker()]).then(() => {
  console.log("/home:", visits.count("/home"));
  console.log("/about:", visits.count("/about"));
});
