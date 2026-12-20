using System.Runtime;

byte[]? sink = null;
for (int i = 0; i < 400_000; i++) sink = new byte[1024]; // 400 MB of short-lived garbage
GC.KeepAlive(sink);
Console.WriteLine($"server GC: {GCSettings.IsServerGC}, latency mode: {GCSettings.LatencyMode}");
Console.WriteLine($"generations: 0 to {GC.MaxGeneration}");
Console.WriteLine($"more gen 0 collections than gen 2: {GC.CollectionCount(0) > GC.CollectionCount(2)}");
