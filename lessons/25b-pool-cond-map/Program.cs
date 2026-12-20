using System.Threading.Channels;
using System.Threading.Tasks;

// The usual C# bounded queue: a bounded Channel, with async producers and consumers.
// WriteAsync waits while it is full, ReadAsync while it is empty. (Monitor.Wait and
// Monitor.Pulse are the condition variable underneath this kind of code.)
var q = Channel.CreateBounded<int>(2);
var sums = new long[2];
var producers = new[] { 0, 1 }.Select(async p =>
{
    for (int i = 0; i < 50; i++) await q.Writer.WriteAsync(p * 100 + i);
});
var consumers = new[] { 0, 1 }.Select(async c =>
{
    for (int i = 0; i < 50; i++) sums[c] += await q.Reader.ReadAsync();
});
await Task.WhenAll(producers.Concat(consumers));
Console.WriteLine($"total of the 100 items: {sums[0] + sums[1]}");
Console.WriteLine($"left in the queue: {q.Reader.Count}");
