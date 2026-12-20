function process(items: string[]): void {
  let count = 0;
  try {
    for (const item of items) {
      console.log("item:", item);
      count++;
    }
  } finally {
    console.log("processed", count, "items");
  }
}

process(["a", "b", "c"]);
