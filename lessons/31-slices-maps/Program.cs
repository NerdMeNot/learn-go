var players = new List<(string Name, int Score)> { ("cy", 70), ("ana", 90), ("bo", 70), ("di", 85) };
// Highest score first; equal scores by name.
players.Sort((a, b) => b.Score != a.Score ? b.Score.CompareTo(a.Score) : string.CompareOrdinal(a.Name, b.Name));
Console.WriteLine($"ranked: {string.Join(" ", players)}");

var scores = new List<int> { 70, 90, 70, 85 };
scores.Sort();
Console.WriteLine($"sorted: {string.Join(" ", scores)}");
int i = scores.BinarySearch(85);
Console.WriteLine($"85 at index {i} {i >= 0}");
Console.WriteLine($"has 100? {scores.Contains(100)}");
Console.WriteLine($"min, max: {scores.Min()} {scores.Max()}");
Console.WriteLine($"unique: {string.Join(" ", scores.Distinct())}");

var ages = new Dictionary<string, int> { ["cy"] = 41, ["ana"] = 30, ["bo"] = 25 };
Console.WriteLine($"keys: {string.Join(" ", ages.Keys.Order(StringComparer.Ordinal))}");
