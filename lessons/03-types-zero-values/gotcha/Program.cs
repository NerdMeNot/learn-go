var p = new Plan("monthly", 30);
int ms = p.Days * 24 * 60 * 60 * 1000;
Console.WriteLine($"trial length in ms: {ms}");

record Plan(string Name, int Days);
