const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

// Stands in for slow work, such as fetching a page.
async function wordCount(text: string): Promise<number> {
  await sleep(50);
  return text.split(/\s+/).length;
}

async function main() {
  const pages = ["go is fun", "goroutines are cheap", "a channel connects goroutines"];
  const counts = await Promise.all(pages.map(wordCount)); // wait for all of them

  counts.forEach((n, i) => console.log(`page ${i}: ${n} words`));
}

main();
