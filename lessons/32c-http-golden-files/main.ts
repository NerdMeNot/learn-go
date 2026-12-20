// Node has no request recorder; a test starts the server on a free port and sends real
// requests, as Go's httptest.NewServer does.
import * as http from "node:http";
import { strict as assert } from "node:assert";
import { test } from "node:test";

function greet(req: http.IncomingMessage, res: http.ServerResponse) {
  const name = new URL(req.url ?? "/", "http://x").searchParams.get("name");
  if (!name) {
    res.writeHead(400, { "Content-Type": "text/plain" }).end("name is required\n");
    return;
  }
  res.writeHead(200, { "Content-Type": "application/json" });
  res.end(JSON.stringify({ greeting: "hello, " + name }));
}

async function withServer(fn: (base: string) => Promise<void>) {
  const server = http.createServer(greet).listen(0, "127.0.0.1");
  await new Promise((ok) => server.once("listening", ok));
  const { port } = server.address() as { port: number };
  try {
    await fn(`http://127.0.0.1:${port}`);
  } finally {
    server.close();
  }
}

test("greet", () =>
  withServer(async (base) => {
    const res = await fetch(`${base}/greet?name=Ada`);
    assert.equal(res.status, 200);
    assert.equal(res.headers.get("content-type"), "application/json");
    assert.equal((await res.json()).greeting, "hello, Ada");
  }));

test("no name", () =>
  withServer(async (base) => {
    const res = await fetch(`${base}/greet`);
    assert.equal(res.status, 400);
  }));
