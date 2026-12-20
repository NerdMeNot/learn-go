var log = new Logger { Debug = false }; // debug logging is off
int[] orders = new int[1000];
for (int i = 0; i < orders.Length; i++) orders[i] = 1000 + i;

long before = GC.GetAllocatedBytesForCurrentThread();
foreach (int id in orders) log.Debugf("processing order {0}", id); // id boxed, plus a params array
Console.WriteLine($"bytes allocated per order: {(GC.GetAllocatedBytesForCurrentThread() - before) / orders.Length}");

class Logger
{
    public bool Debug;

    public void Debugf(string format, params object[] args)
    {
        if (!Debug) return; // nothing is formatted, nothing is written
        Console.Error.WriteLine(format, args);
    }
}
