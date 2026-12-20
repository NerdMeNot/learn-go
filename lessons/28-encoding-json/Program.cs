using System.Text.Json;
using System.Text.Json.Serialization;

var body = """{"name": "Ana", "age": 30, "tags": ["admin", "dev"]}""";

var u = JsonSerializer.Deserialize<User>(body)!;
Console.WriteLine($"decoded: User {u.Name}, {u.Age}, [{string.Join(", ", u.Tags)}]");
Console.WriteLine($"next year: {u.Age + 1}");

u = u with { Age = u.Age + 1 };
Console.WriteLine($"encoded: {JsonSerializer.Serialize(u)}");

record User(
    [property: JsonPropertyName("name")] string Name,
    [property: JsonPropertyName("age")] int Age,
    [property: JsonPropertyName("email"), JsonIgnore(Condition = JsonIgnoreCondition.WhenWritingNull)] string? Email,
    [property: JsonPropertyName("tags")] List<string> Tags);
