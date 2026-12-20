import http from "node:http";
import type { AddressInfo } from "node:net";

const server = http.createServer((req, res) => {
  const m = req.method === "GET" ? /^\/hello\/([^/]+)$/.exec(req.url ?? "") : null;
  if (!m) {
    res.writeHead(404).end("404 page not found\n");
    return;
  }
  res.end(`hello, ${m[1]}\n`);
});

server.listen(0, "127.0.0.1", async () => { // port 0: a free port
  const { port } = server.address() as AddressInfo;
  for (const path of ["/hello/ana", "/bye"]) {
    const resp = await fetch(`http://127.0.0.1:${port}${path}`, { signal: AbortSignal.timeout(5000) });
    console.log(`${path} -> ${resp.status} ${JSON.stringify(await resp.text())}`);
  }
  server.close();
});
