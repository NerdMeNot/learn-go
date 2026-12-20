const commands = ["add", "add", "quit", "add"];
let added = 0;
for (const cmd of commands) {
  switch (cmd) {
    case "add":
      added++;
      break;
    case "quit":
      console.log("quitting");
      break; // stop reading commands
  }
}
console.log("added:", added);
