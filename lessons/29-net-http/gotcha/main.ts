import http from "node:http";
import type { AddressInfo } from "node:net";

const server = http.createServer((req, res) => {
  if (req.headers["authorization"] !== "Bearer secret-token") {
    res.writeHead(401, { "Content-Type": "text/plain" });
    res.end("unauthorized\n");
  }
  res.write("balance: 1024.50\n");
  res.end();
});

server.listen(0, "127.0.0.1", async () => {
  const { port } = server.address() as AddressInfo;
  const resp = await fetch(`http://127.0.0.1:${port}/`);
  console.log("status:", resp.status);
  console.log("body:", JSON.stringify(await resp.text()));
  server.close();
});
