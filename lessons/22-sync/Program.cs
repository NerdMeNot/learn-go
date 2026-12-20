var visits = new Visits();
var workers = Enumerable.Range(0, 4).Select(_ => Task.Run(() =>
{
    for (int i = 0; i < 1000; i++)
    {
        visits.Record("/home");
        if (i % 2 == 0) visits.Record("/about");
    }
})).ToArray();
await Task.WhenAll(workers);
Console.WriteLine($"/home: {visits.Count("/home")}");
Console.WriteLine($"/about: {visits.Count("/about")}");

class Visits
{
    private readonly Lock gate = new(); // guards byPage (System.Threading.Lock, C# 13)
    private readonly Dictionary<string, int> byPage = new();

    public void Record(string page)
    {
        lock (gate) { byPage[page] = byPage.GetValueOrDefault(page) + 1; }
    }

    public int Count(string page)
    {
        lock (gate) { return byPage.GetValueOrDefault(page); }
    }
}
