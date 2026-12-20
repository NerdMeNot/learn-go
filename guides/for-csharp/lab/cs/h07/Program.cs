// async/await: each call returns a Task, and the caller awaits the results.
var tasks = Enumerable.Range(1, 3).Select(Square);
int[] results = await Task.WhenAll(tasks);
Console.WriteLine($"results: {string.Join(", ", results)}");

static async Task<int> Square(int n)
{
    await Task.Delay(10 * n);
    return n * n;
}
