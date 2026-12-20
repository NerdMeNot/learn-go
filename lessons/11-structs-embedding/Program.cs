var p = new Point { X = 1, Y = 2 };
var q = p; // a struct: q is a copy of every field
q.X = 10;

Console.WriteLine($"p: {p}");
Console.WriteLine($"q: {q}");
Console.WriteLine($"p == new Point {{ X = 1, Y = 2 }}: {p == new Point { X = 1, Y = 2 }}");

record struct Point
{
    public int X { get; set; }
    public int Y { get; set; }
}
