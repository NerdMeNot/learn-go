for (int i = 0; i < 3; i++)
{
    Console.Write($"{i} ");
}
Console.WriteLine();

int n = 1;
while (n < 100)
{
    n *= 3;
}
Console.WriteLine($"n: {n}");

string[] words = ["go", "is", "fun"];
for (int i = 0; i < words.Length; i++)
{
    Console.WriteLine($"{i} {words[i]}");
}

int size = "gopher".Length;
if (size > 5)
{
    Console.WriteLine($"long word: {size}");
}

foreach (var day in new[] { "sat", "mon" })
{
    switch (day)
    {
        case "sat":
        case "sun":
            Console.WriteLine($"{day} weekend");
            break; // required: C# will not fall off the end of a case
        default:
            Console.WriteLine($"{day} weekday");
            break;
    }
}
