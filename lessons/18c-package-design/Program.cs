// Static fields are set in the order they are written, then the static
// constructor runs, when the class is first used.
Console.WriteLine($"main: total is {Pkg.Total}");

static class Pkg
{
    public static readonly int Base = Trace("base", 21);
    public static readonly int Total = Trace("total", Base * 2);

    static Pkg()
    {
        Console.WriteLine($"init: total is {Total}");
    }

    static int Trace(string name, int v)
    {
        Console.WriteLine($"set {name} = {v}");
        return v;
    }
}
