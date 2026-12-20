// Reading a missing key throws.
var ages = new Dictionary<string, int> { ["ana"] = 31 };
try
{
    Console.WriteLine($"bo: {ages["bo"]}");
}
catch (KeyNotFoundException e)
{
    Console.WriteLine($"caught: {e.Message}");
}
