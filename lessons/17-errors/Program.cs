static int ParsePort(string s)
{
    if (!int.TryParse(s, out int n))
        throw new FormatException($"parse port \"{s}\": not a whole number");
    if (n < 1 || n > 65535)
        throw new OutOfRange($"parse port \"{s}\": port out of range");
    return n;
}

foreach (var s in new[] { "8080", "eighty", "70000" })
{
    try
    {
        Console.WriteLine($"port: {ParsePort(s)}");
    }
    catch (OutOfRange e)
    {
        Console.WriteLine($"out of range: {e.Message}");
    }
    catch (FormatException e)
    {
        Console.WriteLine($"error: {e.Message}");
    }
}

class OutOfRange(string message) : Exception(message);
