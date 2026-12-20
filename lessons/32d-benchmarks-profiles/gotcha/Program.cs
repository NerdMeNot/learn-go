// The same measurement in C#: allocate a Point per call and throw it away. (This page runs
// a Debug build, in which the JIT does not optimise.)
long Loop(int n)
{
    long sum = 0;
    for (int i = 0; i < n; i++) sum += NewPoint(i, 2).X;
    return sum;
}
Point NewPoint(int x, int y) => new Point(x, y);

for (int i = 0; i < 50; i++) Loop(1_000_000);
long before = GC.GetAllocatedBytesForCurrentThread();
Loop(1_000_000);
Console.WriteLine("bytes allocated per NewPoint: " + (GC.GetAllocatedBytesForCurrentThread() - before) / 1_000_000);

class Point(int x, int y) { public int X = x; public int Y = y; }
