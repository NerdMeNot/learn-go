File.WriteAllText("app.log", "start\n" + new string('x', 100_000) + "\nend\n");

var lines = 0;
foreach (var _ in File.ReadLines("app.log")) lines++;
Console.WriteLine($"lines: {lines}");
