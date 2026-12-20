// Overloads and a default parameter: one name, several shapes of call.
Console.WriteLine(Shapes.Greet("ana"));
Console.WriteLine(Shapes.Greet("ana", "Hi"));
Console.WriteLine(Shapes.Area(2));
Console.WriteLine(Shapes.Area(2, 3));

static class Shapes
{
    public static string Greet(string name, string greeting = "Hello") => $"{greeting}, {name}";
    public static int Area(int side) => side * side;
    public static int Area(int width, int height) => width * height;
}
