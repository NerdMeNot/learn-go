int running = 0;

async Task<string> Search(string query)
{
    Interlocked.Increment(ref running);
    await Task.Delay(200); // a slow backend
    Interlocked.Decrement(ref running);
    return "results for " + query;
}

async Task<string> SearchWithTimeout(string query, int limitMs)
{
    var search = Search(query);
    var first = await Task.WhenAny(search, Task.Delay(limitMs));
    return first == search ? search.Result : "search timed out";
}

foreach (var q in new[] { "go", "select", "timeout" })
{
    Console.WriteLine($"{q}: {await SearchWithTimeout(q, 50)}");
}
await Task.Delay(1000); // long after every search has finished
Console.WriteLine($"searches still running a second later: {running}");
