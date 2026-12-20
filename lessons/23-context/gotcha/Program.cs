using var cts = new CancellationTokenSource(TimeSpan.FromMilliseconds(100));
var sw = System.Diagnostics.Stopwatch.StartNew();
string err = "null";
try
{
    await Process(10, cts.Token);
}
catch (OperationCanceledException e)
{
    err = e.Message;
}
Console.WriteLine($"err: {err}");
Console.WriteLine($"stopped near the 100ms deadline: {sw.ElapsedMilliseconds < 200}");

// Process takes a token, as a method that does slow work should.
static async Task Process(int jobs, CancellationToken ct)
{
    for (int i = 0; i < jobs; i++)
    {
        await Task.Delay(50); // the work for one job
    }
}
