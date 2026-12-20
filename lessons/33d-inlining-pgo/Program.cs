using System.Runtime.CompilerServices;

// C# can ask: AggressiveInlining and NoInlining are hints to the JIT. This page runs a
// Debug build, where the JIT does not optimise, so both allocate their Point.
long Loop(Func<int, int, Point> make, int n)
{
    long sum = 0;
    for (int i = 0; i < n; i++) { var p = make(i, 2); sum += p.X + p.Y; }
    return sum;
}

foreach (var (name, make) in new (string, Func<int, int, Point>)[] { ("inlined hint", Points.New), ("NoInlining", Points.NewCalled) })
{
    Loop(make, 1000);
    long before = GC.GetAllocatedBytesForCurrentThread();
    Loop(make, 1_000_000);
    Console.WriteLine($"bytes allocated per call, {name}: {(GC.GetAllocatedBytesForCurrentThread() - before) / 1_000_000}");
}

class Point(int x, int y) { public int X = x; public int Y = y; }

static class Points
{
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static Point New(int x, int y) => new Point(x, y);

    [MethodImpl(MethodImplOptions.NoInlining)]
    public static Point NewCalled(int x, int y) => new Point(x, y);
}
