int count = 0; // a local must be given a value before it is read
var name = "Ada";
string city = "London";

var (x, y) = (1, 2);
(x, y) = (y, x);

count = count + 1;
Console.WriteLine($"count: {count}");
Console.WriteLine($"name: {name} city: {city}");
Console.WriteLine($"x: {x} y: {y}");
