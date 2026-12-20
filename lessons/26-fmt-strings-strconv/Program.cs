using System.Text;

var p = new Point(3, 4);
Console.WriteLine($"{p} {p.GetType().Name}");
Console.WriteLine($"[{3.14159,5:F1}] [{"go",-5}] [{42:D5}] \"hi\"");

var parts = "ana, 30 ,  Lisbon".Split(',').Select(s => s.Trim()).ToArray();
Console.WriteLine($"{parts.Length} {string.Join("|", parts)}");

var age = int.Parse(parts[1]);
Console.WriteLine($"age: {age + 1} null");

Console.WriteLine($"error: {int.TryParse("thirty", out _)}"); // int.Parse would throw

var b = new StringBuilder();
for (var i = 0; i < 3; i++) b.Append($"{i};");
Console.WriteLine(b);

record Point(int X, int Y);
