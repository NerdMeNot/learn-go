using System.Diagnostics;

// .NET has no benchmark runner built in; BenchmarkDotNet is the usual library. A Stopwatch
// around a warmed-up loop stands in (and this page runs a Debug build).
var text = string.Concat(Enumerable.Repeat("the quick brown fox jumps over the lazy dog\n", 100));

int CountFields(string s) => s.Split((char[]?)null, StringSplitOptions.RemoveEmptyEntries).Length;

int CountWords(string s)
{
    int n = 0;
    bool inWord = false;
    foreach (char c in s)
    {
        bool space = c == ' ' || c == '\n' || c == '\t';
        if (!space && !inWord) n++;
        inWord = !space;
    }
    return n;
}

foreach (var (name, f) in new (string, Func<string, int>)[] { ("CountFields", CountFields), ("CountWords", CountWords) })
{
    const int runs = 20000;
    long sink = 0;
    for (int i = 0; i < runs; i++) sink += f(text); // warm-up for the JIT
    var sw = Stopwatch.StartNew();
    for (int i = 0; i < runs; i++) sink += f(text);
    Console.WriteLine($"{name}: {sw.Elapsed.TotalNanoseconds / runs:F0} ns per call ({runs} runs, sink {sink})");
}
