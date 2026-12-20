// The C# habit: call the parser, let a bad input throw, catch it further up.
try
{
    int n = int.Parse("abc");
    Console.WriteLine($"n = {n}");
}
catch (FormatException e)
{
    Console.WriteLine($"caught: {e.Message}");
}
