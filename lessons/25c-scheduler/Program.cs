using System.Diagnostics;
using System.IO;
using System.Linq;

static string OsThreads() =>
    File.ReadLines("/proc/self/status").First(l => l.StartsWith("Threads:")).Split((char[]?)null, StringSplitOptions.RemoveEmptyEntries)[1];

const int tasks = 1000;
var start = Stopwatch.StartNew();
var all = Enumerable.Range(0, tasks).Select(_ => Task.Delay(1000)).ToArray(); // waiting, not computing
Console.WriteLine($"tasks waiting: {tasks}");
Console.WriteLine($"OS threads: {OsThreads()}");
await Task.WhenAll(all);
Console.WriteLine($"all done in under 2s: {start.ElapsedMilliseconds < 2000}");
