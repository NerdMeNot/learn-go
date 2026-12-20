static byte[] LoadConfig(string path)
{
    try
    {
        return File.ReadAllBytes(path);
    }
    catch (IOException e)
    {
        throw new InvalidOperationException("load config", e); // keeps e as InnerException
    }
}

try
{
    var data = LoadConfig("app.json");
    Console.WriteLine($"config: {data.Length} bytes");
}
catch (InvalidOperationException e) when (e.InnerException is FileNotFoundException)
{
    Console.WriteLine("no config file, using defaults");
}
