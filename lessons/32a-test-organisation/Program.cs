// .NET has no test runner in the base library (xUnit, NUnit and MSTest are packages);
// plain checks stand in here.
static Dictionary<string, string> LoadConfig(string path)
{
    var cfg = new Dictionary<string, string>();
    foreach (var raw in File.ReadAllLines(path))
    {
        var line = raw.Trim();
        if (line == "" || line.StartsWith('#')) continue;
        var i = line.IndexOf('=');
        if (i < 0) throw new FormatException($"{path}: no = in {line}");
        cfg[line[..i].Trim()] = line[(i + 1)..].Trim();
    }
    return cfg;
}

var dir = Directory.CreateTempSubdirectory("app-").FullName;
try
{
    var conf = Path.Combine(dir, "app.conf");
    File.WriteAllText(conf, "# shop settings\nport = 8080\nname = shop\n");
    var cfg = LoadConfig(conf);
    if (cfg.Count != 2 || cfg["port"] != "8080" || cfg["name"] != "shop") throw new Exception("wrong config");
    Console.WriteLine("ok: loads a config");
    try { LoadConfig(Path.Combine(dir, "missing.conf")); throw new Exception("no error"); }
    catch (FileNotFoundException) { Console.WriteLine("ok: missing file"); }
}
finally
{
    Directory.Delete(dir, recursive: true);
}
