string[] words = ["pipelines", "go", "worker", "fan", "out", "in"];
int running = 0, most = 0;
var gate = new object();

async Task<string> Shout(string word)
{
    lock (gate) { running++; most = Math.Max(most, running); }
    await Task.Delay(word.Length * 10); // the slow part
    lock (gate) { running--; }
    return word.ToUpperInvariant();
}

// A SemaphoreSlim is the limit; Task.WhenAll keeps the results in order.
async Task<TOut[]> ParallelMap<TIn, TOut>(IEnumerable<TIn> items, int limit, Func<TIn, Task<TOut>> f)
{
    using var slots = new SemaphoreSlim(limit);
    return await Task.WhenAll(items.Select(async item =>
    {
        await slots.WaitAsync();
        try { return await f(item); }
        finally { slots.Release(); }
    }));
}

var output = await ParallelMap(words, 3, Shout);
Console.WriteLine($"[{string.Join(" ", output)}]");
Console.WriteLine($"calls at once, at most: {most}");
