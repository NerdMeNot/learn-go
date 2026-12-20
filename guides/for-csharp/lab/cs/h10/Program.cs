// A C# string is UTF-16: Length counts 16-bit code units, and s[1] is a char.
var s = "héllo";
Console.WriteLine(s.Length);
Console.WriteLine(s[1]);
Console.WriteLine(s.Substring(0, 2));
