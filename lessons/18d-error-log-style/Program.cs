// Structured logging (ILogger) comes with Microsoft.Extensions.Logging, a
// package; plain Console lines keep this program to the base library.
static void Log(string level, string msg, string attrs) =>
    Console.WriteLine($"level={level} msg=\"{msg}\" {attrs}");

static byte[] LoadConfig(string path)
{
    try
    {
        return File.ReadAllBytes(path);
    }
    catch (FileNotFoundException e)
    {
        throw new FileNotFoundException($"load config: {e.Message}", path, e);
    }
}

byte[] data;
try
{
    data = LoadConfig("app.json");
}
catch (FileNotFoundException e)
{
    Log("WARN", "using default config", $"err=\"{e.Message}\"");
    data = "{}"u8.ToArray();
}
Log("INFO", "started", $"config_bytes={data.Length} port=8080");
