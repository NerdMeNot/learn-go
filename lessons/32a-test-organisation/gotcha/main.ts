function run(): number {
  console.log("tests ran");
  return 0;
}

console.log("setup");
try {
  process.exit(run()); // ends the process at once
} finally {
  console.log("teardown");
}
