// The nearest built-in shape is an async generator: values arrive one at a time,
// and the for await loop ends when the generator returns.
async function* produce(text: string): AsyncGenerator<string> {
  for (const w of text.split(" ")) {
    yield w;
  }
}

async function main() {
  const words = produce("share memory by communicating");
  for await (const w of words) {
    console.log("got:", w);
  }
  const after = await words.next();
  console.log("after the end:", after);
}

main();
