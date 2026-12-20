// Two threads add to one int. count++ is a read, an add and a write.
int count = 0;
var threads = new[] { new Thread(Work), new Thread(Work) };
foreach (var t in threads) t.Start();
foreach (var t in threads) t.Join();
Console.WriteLine($"count = {count}");

void Work()
{
    for (int i = 0; i < 10_000_000; i++) count++;
}
