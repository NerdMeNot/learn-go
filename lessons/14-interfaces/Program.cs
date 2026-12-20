var shapes = new List<IShape> { new Rect(3, 4), new Circle(1) };
foreach (var s in shapes)
{
    Console.WriteLine($"area: {s.Area():F2}");
}
Console.WriteLine($"total: {shapes.Sum(s => s.Area()):F2}");

interface IShape
{
    double Area();
}

// C# needs ": IShape" written on each type.
record Rect(double W, double H) : IShape
{
    public double Area() => W * H;
}

record Circle(double R) : IShape
{
    public double Area() => Math.PI * R * R;
}
