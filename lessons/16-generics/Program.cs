static T Largest<T>(List<T> xs) where T : IComparable<T>
{
    T best = xs[0];
    foreach (T x in xs.Skip(1))
    {
        if (x.CompareTo(best) > 0) best = x;
    }
    return best;
}

Console.WriteLine($"largest int: {Largest(new List<int> { 3, 9, 4 })}");
Console.WriteLine($"largest string: {Largest(new List<string> { "pear", "apple", "fig" })}");

var s = new Stack<string>();
s.Push("a");
s.Push("b");
s.TryPop(out var top);
Console.WriteLine($"pop: {top}");
s.Pop();
bool ok = s.TryPop(out top);
Console.WriteLine($"pop on empty: \"{top}\" {ok}");

class Stack<T>
{
    private readonly List<T> items = new();
    public void Push(T x) => items.Add(x);
    public T Pop() { var x = items[^1]; items.RemoveAt(items.Count - 1); return x; }
    public bool TryPop(out T x)
    {
        x = default!;
        if (items.Count == 0) return false;
        x = Pop();
        return true;
    }
}
