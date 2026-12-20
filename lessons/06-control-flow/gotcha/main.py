commands = ["add", "add", "quit", "add"]
added = 0
for cmd in commands:
    match cmd:
        case "add":
            added += 1
        case "quit":
            print("quitting")
            break  # stop reading commands
print("added:", added)
