using System.Diagnostics;
using System.Runtime.InteropServices;
using System.Threading.Channels;

var cts = new CancellationTokenSource();
// Cancel = true replaces the default (terminate) with our own shutdown.
using var reg = PosixSignalRegistration.Create(PosixSignal.SIGTERM, ctx => { ctx.Cancel = true; cts.Cancel(); });

var jobs = Channel.CreateUnbounded<int>();
async Task Worker(CancellationToken stop) // finishes the job in hand, then stops
{
    try
    {
        await foreach (var n in jobs.Reader.ReadAllAsync(stop))
        {
            await Task.Delay(50); // the job, deliberately not given the token
            Console.WriteLine($"worker: finished job {n}");
        }
    }
    catch (OperationCanceledException) { Console.WriteLine("worker: stopping"); }
}

var worker = Worker(cts.Token);
for (int n = 1; n <= 3; n++) await jobs.Writer.WriteAsync(n);
await Task.Delay(120); // job 3 is running...
Process.Start("sh", $"-c \"kill -TERM {Environment.ProcessId}\"")!.WaitForExit(); // ...when Kubernetes sends the signal

await worker; // main owns the worker: it waits for it
Console.WriteLine("main: clean exit");
