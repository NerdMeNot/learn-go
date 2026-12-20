using System.Text.Json;

var body = """{"name": "Ana", "age": 30}""";
var data = JsonSerializer.Deserialize<Dictionary<string, object>>(body)!;

// Each value is a JsonElement, not a string or an int.
var name = (string)data["name"];
var age = (int)data["age"];
Console.WriteLine($"{name} next year: {age + 1}");
