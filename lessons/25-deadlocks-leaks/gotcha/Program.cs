static string Query(string replica) => "result from " + replica;

// The other tasks still finish; nothing waits for anyone to read their results.
static async Task<string> First(string[] replicas)
{
    var tasks = replicas.Select(r => Task.Run(() => Query(r)));
    return await await Task.WhenAny(tasks);
}

for (int i = 0; i < 5; i++) await First(["a", "b", "c"]);
Console.WriteLine("done: nothing is left waiting");
