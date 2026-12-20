(int, Exception?) Atoi(string s)
{
    try
    {
        return (int.Parse(s), null);
    }
    catch (FormatException e)
    {
        return (0, e);
    }
}

(int, Exception?) Sum(string[] fields)
{
    int total = 0;
    Exception? err = null;
    foreach (var f in fields)
    {
        var (n, err) = Atoi(f); // a second err inside the loop
        if (err != null)
        {
            break;
        }
        total += n;
    }
    return (total, err);
}

var (total, err) = Sum(["10", "20", "x", "5"]);
Console.WriteLine($"total: {total}");
Console.WriteLine($"err: {err?.Message}");
