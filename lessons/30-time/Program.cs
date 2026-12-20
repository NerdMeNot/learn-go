using System.Globalization;

var start = new DateTime(2026, 11, 28, 15, 30, 0, DateTimeKind.Utc);
var timeout = TimeSpan.FromSeconds(90);
Console.WriteLine($"timeout: {timeout}");

var end = start + timeout;
Console.WriteLine($"end: {end:yyyy-MM-dd HH:mm:ss}");
Console.WriteLine($"RFC 3339: {end:yyyy-MM-ddTHH:mm:ssK}");

var xmas = DateTime.ParseExact("2026-12-25", "yyyy-MM-dd", CultureInfo.InvariantCulture,
    DateTimeStyles.AssumeUniversal | DateTimeStyles.AdjustToUniversal);
Console.WriteLine($"until Christmas: {xmas - start}");
Console.WriteLine($"before? {start < xmas}");
