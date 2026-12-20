using System.Text.Json;

var tags = JsonSerializer.Deserialize<List<JsonElement>>("""["go", "web", "go", ["a", "b"]]""")!;
Console.WriteLine($"tags: {tags.Count}");
var unique = tags.Distinct().ToList();
Console.WriteLine($"unique: {string.Join(", ", unique)} ({unique.Count} items)");
