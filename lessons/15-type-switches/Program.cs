using System.Text;

foreach (var item in new object?[] { 42, "héllo", new[] { 1, 2, 3 }, null, 2.5 })
{
    Console.WriteLine(Describe(item));
}

object v = "hi";
Console.WriteLine($"string? {(v is string s ? s : "")} {v is string}");
Console.WriteLine($"int? {(v is int n ? n : 0)} {v is int}");

static string Describe(object? v) => v switch
{
    null => "nothing",
    int n => $"int {n}, doubled {n * 2}",
    string s => $"string \"{s}\", {Encoding.UTF8.GetByteCount(s)} bytes",
    int[] a => $"slice of {a.Length} ints",
    _ => $"something else: {v}",
};
