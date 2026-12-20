var registry = new Dictionary<string, Handle>(); // every open handle, for a debug page

Handle Open(string name)
{
    var h = new Handle(name);
    registry[name] = h;
    return h;
}

foreach (var name in new[] { "a", "b", "c" }) Open(name); // used and dropped at once
GC.Collect();
GC.WaitForPendingFinalizers();
Console.WriteLine($"handles cleaned up: {Handle.Cleaned} of 3");
Console.WriteLine($"still in the registry: {registry.Count}");

class Handle(string name)
{
    public static int Cleaned;
    public string Name = name;
    ~Handle() => Interlocked.Increment(ref Cleaned); // a finalizer: runs after h is collected
}
