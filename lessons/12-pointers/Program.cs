// C# has ref parameters: the method works on the caller's variable.
static void Double(ref int n) => n *= 2;

int x = 21;
ref int p = ref x; // p is another name for x
Console.WriteLine($"x: {x}  p: {p}");
p = 22;
Console.WriteLine($"x after p = 22: {x}");

Double(ref x);
Console.WriteLine($"x after Double(ref x): {x}");

int? none = null;
Console.WriteLine($"none == null: {none == null}");
