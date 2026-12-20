// JSON.parse throws on bad input, and the catch block sees it.
const text = '{"host": "example.com", "port": 80a}';
try {
  const cfg = JSON.parse(text);
  console.log(`connecting to ${cfg.host} on port ${cfg.port}`);
} catch (e) {
  console.log("bad config:", (e as Error).message);
}
