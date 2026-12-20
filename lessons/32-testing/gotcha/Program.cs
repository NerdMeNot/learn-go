static List<string> Words(string s) =>
    s.Split((char[]?)null, StringSplitOptions.RemoveEmptyEntries).Select(w => w.ToLowerInvariant()).ToList();

foreach (var (given, want) in new[] { ("Go Test", new List<string> { "go", "test" }), ("", new List<string>()) }) {
    var got = Words(given);
    // Lists are compared by reference with ==; tests compare contents (SequenceEqual, Assert.Equal).
    Console.WriteLine($"words(\"{given}\") = [{string.Join(", ", got)}], want [{string.Join(", ", want)}]: same? {got.SequenceEqual(want)}");
}
