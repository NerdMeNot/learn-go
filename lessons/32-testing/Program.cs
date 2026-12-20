using System.Text.RegularExpressions;

// .NET has no test runner in the base library (xUnit, NUnit and MSTest are packages);
// plain checks stand in here.
static string Slug(string title) =>
    string.Join("-", Regex.Matches(title.ToLowerInvariant(), @"[\p{L}\p{N}]+").Select(m => m.Value));

var cases = new[] {
    ("simple", "Hello, World!", "hello-world"),
    ("extra spaces", "  Go   testing  ", "go-testing"),
    ("accents", "Café Crème", "café-crème"),
    ("empty", "", ""),
};
foreach (var (name, given, want) in cases) {
    var got = Slug(given);
    if (got != want) throw new Exception($"{name}: got {got}, want {want}");
    Console.WriteLine($"ok: {name}");
}
