class Counter {
  n = 0;

  inc(): void { // `this` is the object itself, never a copy
    this.n++;
  }
}

const c = new Counter();

async function worker() {
  for (let i = 0; i < 250; i++) {
    c.inc();
    await null;
  }
}

Promise.all([worker(), worker(), worker(), worker()]).then(() => console.log("count:", c.n));
