// A class is a reference type: assignment copies the reference, so b and a are one object.
var a = new PointClass { X = 1 };
var b = a;
b.X = 99;
Console.WriteLine($"class:  a.X = {a.X}");

// A struct is a value type: assignment copies the value.
var s = new PointStruct { X = 1 };
var t = s;
t.X = 99;
Console.WriteLine($"struct: s.X = {s.X}");

// foreach over a List of class objects hands out references, so the change sticks.
var people = new List<Person> { new() { Age = 30 }, new() { Age = 40 } };
foreach (var p in people) p.Age++;
Console.WriteLine($"ages: {people[0].Age}, {people[1].Age}");

class PointClass { public int X; }
struct PointStruct { public int X; }
class Person { public int Age; }
