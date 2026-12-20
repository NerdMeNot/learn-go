using System.Text.Json;
using System.Text.Json.Serialization;

var products = new[] { new Product("mug", 0), new Product("pen", 12) }; // the mug is sold out
Console.WriteLine(JsonSerializer.Serialize(products));

record Product(
    [property: JsonPropertyName("name")] string Name,
    [property: JsonPropertyName("stock"), JsonIgnore(Condition = JsonIgnoreCondition.WhenWritingDefault)] int Stock);
