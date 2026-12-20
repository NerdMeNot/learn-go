// Tasks run on the shared thread pool; WhenAll waits for every one.
var tasks = Enumerable.Range(1, 5).Select(n => Task.Run(() => n * n));
var squares = (await Task.WhenAll(tasks)).Order().ToList();
Console.WriteLine($"squares: [{string.Join(" ", squares)}]");
