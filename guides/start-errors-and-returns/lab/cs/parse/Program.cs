// Parse a number from input, and report the failure.
foreach (var s in new[] { "42", "forty-two" })
{
    try
    {
        Console.WriteLine($"\"{s}\": got {int.Parse(s)}");
    }
    catch (FormatException e)
    {
        Console.WriteLine($"\"{s}\": failed: {e.Message}");
    }
}

// TryParse: a bool for success, and the number through an out parameter.
bool ok = int.TryParse("forty-two", out int n);
Console.WriteLine($"TryParse: ok={ok}, n={n}");
