var ages = new Dictionary<string, int> { ["ana"] = 30, ["bo"] = 25 };
ages["cy"] = 41;

Console.WriteLine($"ana: {ages["ana"]}");
Console.WriteLine($"zed: {ages.GetValueOrDefault("zed")}"); // ages["zed"] would throw

bool ok = ages.TryGetValue("zed", out int age);
Console.WriteLine($"zed there? {ok} {age}");

ages.Remove("bo");
Console.WriteLine($"len: {ages.Count}");

foreach (var name in ages.Keys.Order())
{
    Console.WriteLine($"{name} {ages[name]}");
}
