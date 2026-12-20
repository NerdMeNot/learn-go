import * as http from "node:http";

const srv = http.createServer((req, res) => {
  process.kill(process.pid, "SIGTERM"); // a deploy starts while this request runs
  setTimeout(() => res.end("your order is saved"), 200);
});

process.on("SIGTERM", () => {
  // close stops accepting and calls back once every connection has ended.
  srv.close(() => console.log("server stopped"));
  srv.closeIdleConnections();
});

srv.listen(0, "127.0.0.1", () => {
  const { port } = srv.address() as { port: number };
  http.get(`http://127.0.0.1:${port}`, { agent: false }, (res) => {
    let body = "";
    res.on("data", (c) => (body += c));
    res.on("end", () => console.log("client got:", body));
  });
});
