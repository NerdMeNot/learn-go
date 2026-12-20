// hh is the 12-hour clock; HH is the 24-hour one.
static string Stamp(DateTime t) => t.ToString("yyyy-MM-dd hh:mm:ss");

var opened = new DateTime(2026, 11, 28, 9, 15, 0, DateTimeKind.Utc);
var closed = new DateTime(2026, 11, 28, 15, 30, 0, DateTimeKind.Utc);
Console.WriteLine($"opened: {Stamp(opened)}");
Console.WriteLine($"closed: {Stamp(closed)}");
