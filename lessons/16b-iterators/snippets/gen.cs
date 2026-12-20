IEnumerable<int> Numbers()
{
    try
    {
        for (int i = 1; i <= 3; i++)
        {
            Console.WriteLine($"generator: yielding {i}");
            yield return i;
        }
    }
    finally
    {
        Console.WriteLine("generator: cleanup");
    }
}

var g = Numbers();
foreach (var n in g)
{
    Console.WriteLine($"loop got {n}");
    if (n == 2) break;
}
Console.WriteLine("after the loop");
Console.WriteLine("second loop over the same sequence:");
foreach (var n in g)
{
    Console.WriteLine($"loop got {n}");
    if (n == 1) break;
}
Console.WriteLine("end of program");
