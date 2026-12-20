var gate = new object();
int total = 0;

// Four threads each add 1 to one shared total, 100,000 times.
var threads = Enumerable.Range(0, 4).Select(_ => new Thread(() =>
{
    for (int i = 0; i < 100_000; i++)
    {
        lock (gate)
        {
            total++;
        }
    }
})).ToList();
threads.ForEach(t => t.Start());
threads.ForEach(t => t.Join());
Console.WriteLine($"total: {total}");
