// default(T) is C#'s zero value; a local must still be assigned before it is read.
int count = default;
double price = default;
string? name = default;
bool done = default;
Console.WriteLine($"count={count} price={price} name={name ?? "null"} done={done}");

int n = 7;
double half = (double)n / 2; // n / 2 would be integer division, 3
Console.WriteLine($"half: {half}");
Console.WriteLine($"back to int: {(int)half}");
Console.WriteLine("as text: " + n + " items");
