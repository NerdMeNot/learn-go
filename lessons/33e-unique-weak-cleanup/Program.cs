string[] countries = ["Germany", "Netherlands", "United Kingdom"];
const int n = 1_000_000;

int DistinctObjects(string[] xs) => new HashSet<string>(xs, ReferenceEqualityComparer.Instance).Count;

var plain = new string[n];
for (int i = 0; i < n; i++) plain[i] = new string(countries[i % 3].AsSpan()); // a fresh copy each
Console.WriteLine($"string objects, plain:    {DistinctObjects(plain)}");
var interned = new string[n];
for (int i = 0; i < n; i++) interned[i] = string.Intern(plain[i]); // the runtime's intern pool
Console.WriteLine($"string objects, interned: {DistinctObjects(interned)}");
Console.WriteLine($"same country, same object: {ReferenceEquals(interned[0], interned[3])}");
