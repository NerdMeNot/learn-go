IEnumerable<int> Fib()
{
    var (a, b) = (0, 1);
    while (true)
    {
        yield return a;
        (a, b) = (b, a + b);
    }
}

var small = new List<int>();
foreach (var n in Fib())
{
    if (n > 50) break;
    small.Add(n);
}
Console.WriteLine($"under 50: [{string.Join(" ", small)}]");

string[] steps = ["mix", "bake", "eat"];
for (int i = steps.Length - 1; i >= 0; i--)
{
    Console.WriteLine($"undo {i} {steps[i]}");
}
