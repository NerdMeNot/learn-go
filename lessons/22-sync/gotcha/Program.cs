// A struct, the nearest C# has to a Go struct value. Its instance methods still
// get `this` by reference, so Inc changes the variable it is called on.
var c = new Counter();
var workers = Enumerable.Range(0, 4).Select(_ => Task.Run(() =>
{
    for (int i = 0; i < 250; i++) c.Inc();
})).ToArray();
await Task.WhenAll(workers);
Console.WriteLine($"count: {c.N}");

struct Counter
{
    private readonly object gate = new();
    public int N;

    public Counter() { }

    public void Inc()
    {
        lock (gate) { N++; }
    }
}
