static byte[] Load(int i)
{
    var data = new byte[1 << 20]; // a 1 MiB file, read whole
    Array.Fill(data, (byte)i);
    return data;
}

static Memory<byte> Header(int i) => Load(i).AsMemory(0, 64); // a view over the whole array

var headers = new List<Memory<byte>>();
for (int i = 0; i < 100; i++) headers.Add(Header(i));
long mb = GC.GetTotalMemory(forceFullCollection: true) >> 20;
Console.WriteLine($"headers kept: {headers.Count} x {headers[0].Length} bytes");
Console.WriteLine($"heap after a full collection, 100 MB or more: {mb >= 100}");
