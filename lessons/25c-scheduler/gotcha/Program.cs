using System.Diagnostics;
using System.Threading;

// Pin the whole process to one CPU: only one thread runs at a time.
if (OperatingSystem.IsLinux() || OperatingSystem.IsWindows())
    Process.GetCurrentProcess().ProcessorAffinity = 1;
long counter = 0;
var start = new Barrier(2);
void Work()
{
    start.SignalAndWait(); // both threads begin together
    for (int i = 0; i < 100_000_000; i++) counter++;
}
var a = new Thread(Work);
var b = new Thread(Work);
a.Start(); b.Start();
a.Join(); b.Join();
Console.WriteLine($"counter: {counter}");
