using System.Threading.Channels;

static string Check(string name) => $"{name}: ok";

var results = Channel.CreateUnbounded<string>();
foreach (var name in new[] { "ana", "ben" })
{
    await results.Writer.WriteAsync(Check(name)); // queue the result for later
}
results.Writer.Complete();

await foreach (var r in results.Reader.ReadAllAsync())
{
    Console.WriteLine(r);
}
