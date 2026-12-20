using System.Text;

var s = "héllo, 世界";
Console.WriteLine($"bytes: {Encoding.UTF8.GetByteCount(s)}");
Console.WriteLine($"characters: {s.EnumerateRunes().Count()}");
Console.WriteLine($"upper: {s.ToUpperInvariant()}");
Console.WriteLine($"has 世界: {s.Contains("世界")}");

int at = 0;
foreach (Rune r in "hé世".EnumerateRunes()) // at counts UTF-16 units
{
    Console.WriteLine($"at {at}: {r}");
    at += r.Utf16SequenceLength;
}

var b = new StringBuilder();
for (int n = 0; n < 3; n++) b.Append($"{n};");
Console.WriteLine($"built: {b}");
