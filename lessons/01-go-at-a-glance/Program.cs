static string Greet(string name)
{
    return "Hello, " + name + "!";
}

static (int, int) Divide(int a, int b)
{
    return (a / b, a % b);
}

Console.WriteLine(Greet("Ada"));

int total = 0;
for (int n = 1; n <= 4; n++)
{
    total += n;
}
Console.WriteLine($"total: {total}");

var (q, r) = Divide(17, 5);
Console.WriteLine($"17 / 5 = {q} remainder {r}");

string[] names = ["Ada", "Grace"];
for (int i = 0; i < names.Length; i++)
{
    if (i > 0)
    {
        Console.WriteLine($"then {names[i]}");
    }
    else
    {
        Console.WriteLine($"first {names[i]}");
    }
}
