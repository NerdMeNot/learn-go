string[] commands = ["add", "add", "quit", "add"];
int added = 0;
foreach (var cmd in commands)
{
    switch (cmd)
    {
        case "add":
            added++;
            break;
        case "quit":
            Console.WriteLine("quitting");
            break; // stop reading commands
    }
}
Console.WriteLine($"added: {added}");
