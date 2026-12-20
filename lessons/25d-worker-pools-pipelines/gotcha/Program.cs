using System.Threading.Channels;

var jobs = Channel.CreateUnbounded<int>();
var results = Channel.CreateUnbounded<int>(); // CreateBounded<int>(3) would make the writers wait
for (int n = 1; n <= 10; n++) await jobs.Writer.WriteAsync(n);
jobs.Writer.Complete();

var workers = Enumerable.Range(0, 3).Select(_ => Task.Run(async () =>
{
    await foreach (var n in jobs.Reader.ReadAllAsync()) await results.Writer.WriteAsync(n * n);
})).ToArray();

await Task.WhenAll(workers); // wait for the workers to finish...
results.Writer.Complete();
int sum = 0;
await foreach (var sq in results.Reader.ReadAllAsync()) sum += sq; // ...then add up what they sent
Console.WriteLine($"sum of squares: {sum}");
