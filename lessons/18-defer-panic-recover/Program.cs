using System.Text;

static string? Process(string name, byte[] data)
{
    Console.WriteLine($"open {name}");
    try
    {
        Console.WriteLine("lock");
        try
        {
            Console.WriteLine($"fourth byte: {data[3]}");
        }
        finally
        {
            Console.WriteLine("unlock");
        }
    }
    catch (IndexOutOfRangeException e)
    {
        return $"process {name}: caught: {e.Message}";
    }
    finally
    {
        Console.WriteLine($"close {name}");
    }
    return null;
}

Console.WriteLine($"result: {Process("good.gif", Encoding.ASCII.GetBytes("GIF89a")) ?? "null"}");
Console.WriteLine($"result: {Process("bad.gif", Encoding.ASCII.GetBytes("GI")) ?? "null"}");
