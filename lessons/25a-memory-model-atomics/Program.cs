using System.Linq;
using System.Threading;
using System.Threading.Tasks;

var stats = new Stats();
var handlers = Enumerable.Range(0, 4).Select(w => Task.Run(() => // tasks on the thread pool
{
    for (int i = 0; i < 1000; i++) stats.Observe((i * 7 + w * 13) % 997); // made-up latencies
}));
await Task.WhenAll(handlers);
Console.WriteLine($"requests: {Interlocked.Read(ref stats.Requests)}");
Console.WriteLine($"slowest: {Interlocked.Read(ref stats.Slowest)} ms");

class Stats
{
    public long Requests;
    public long Slowest;

    public void Observe(long ms)
    {
        Interlocked.Increment(ref Requests);
        while (true) // raise Slowest to ms, unless another thread got there first
        {
            long old = Interlocked.Read(ref Slowest);
            if (ms <= old || Interlocked.CompareExchange(ref Slowest, ms, old) == old) return;
        }
    }
}
