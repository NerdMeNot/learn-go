int n = 7;
object? kept = null; // outlives every call

// Bytes this thread allocated while running the action `calls` times.
static long BytesPerCall(int calls, Action action)
{
    long before = GC.GetAllocatedBytesForCurrentThread();
    for (int i = 0; i < calls; i++) action();
    return (GC.GetAllocatedBytesForCurrentThread() - before) / calls;
}

Console.WriteLine("bytes allocated per call:");
Console.WriteLine($"  class, used and dropped:  {BytesPerCall(1_000_000, () => { var p = new PointClass(n, n); n = p.X + p.Y - n; })}");
Console.WriteLine($"  struct, used and dropped: {BytesPerCall(1_000_000, () => { var p = new PointStruct(n, n); n = p.X + p.Y - n; })}");
Console.WriteLine($"  struct, stored as object: {BytesPerCall(1_000_000, () => { kept = new PointStruct(n, n); })}");

record class PointClass(int X, int Y);
record struct PointStruct(int X, int Y);
