static void Process(string[] items)
{
    int count = 0;
    try
    {
        foreach (var item in items)
        {
            Console.WriteLine($"item: {item}");
            count++;
        }
    }
    finally
    {
        Console.WriteLine($"processed {count} items");
    }
}

Process(new[] { "a", "b", "c" });
