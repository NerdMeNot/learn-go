// `using var` disposes at the end of the enclosing block: here, each loop iteration.
foreach (var name in new[] { "a", "b", "c" })
{
    using var r = new Resource(name);
    Console.WriteLine($"work {name}");
}
Console.WriteLine("loop done");

class Resource : IDisposable
{
    private readonly string name;
    public Resource(string name) { this.name = name; Console.WriteLine($"open {name}"); }
    public void Dispose() => Console.WriteLine($"close {name}");
}
