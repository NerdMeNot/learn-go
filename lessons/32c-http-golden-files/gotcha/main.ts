import * as http from "node:http";

const server = http.createServer((req, res) => {
  res.write('{"greeting":"hello"}');
  res.setHeader("Content-Type", "application/json"); // after the body
  res.end();
});
server.listen(0, "127.0.0.1", () => {
  const { port } = server.address() as { port: number };
  http.get(`http://127.0.0.1:${port}/`, (res) => {
    console.log("client gets Content-Type:", res.headers["content-type"]);
    server.close();
  });
});
