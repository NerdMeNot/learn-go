static long RssMB() => long.Parse(File.ReadAllText("/proc/self/statm").Split(' ')[1]) * 4096 >> 20;
static string Size(long mb) => mb < 50 ? "under 50 MB" : "150 MB or more";

byte[][]? cache = new byte[200_000][];
for (int i = 0; i < cache.Length; i++)
{
    cache[i] = new byte[1024];
    Array.Fill(cache[i], (byte)i); // a 200 MB spike
}
Console.WriteLine($"during the spike, RSS: {Size(RssMB())}");
cache = null;
GC.Collect(); // a full, blocking collection
GC.WaitForPendingFinalizers();
Console.WriteLine($"after dropping it, RSS: {Size(RssMB())}");
