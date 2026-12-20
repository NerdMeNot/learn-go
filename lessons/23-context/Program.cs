// One deadline, 100ms from now, for everything that gets this token.
using var cts = new CancellationTokenSource(TimeSpan.FromMilliseconds(100));

foreach (var (name, took) in new[] { ("fast", 10), ("slow", 500) })
{
    try
    {
        Console.WriteLine(await Fetch(name, took, cts.Token));
    }
    catch (OperationCanceledException e)
    {
        Console.WriteLine($"{name}: {e.Message}");
    }
}

static async Task<string> Fetch(string name, int took, CancellationToken ct)
{
    await Task.Delay(took, ct);
    return $"{name}: done";
}
