(int, int) DivMod(int a, int b) => (a / b, a % b); // a tuple

int Sum(params int[] nums) => nums.Sum();

Func<int> Counter()
{
    int count = 0;
    return () => ++count;
}

var (q, r) = DivMod(17, 5);
Console.WriteLine($"17 / 5: {q} remainder {r}");

Console.WriteLine($"sum: {Sum(1, 2, 3)} {Sum()}");
int[] nums = [4, 5, 6];
Console.WriteLine($"sum of a slice: {Sum(nums)}");

Func<string, string> shout = s => s.ToUpper(); // a function is a value
Console.WriteLine($"shout: {shout("go")}");

var next = Counter();
next();
next();
Console.WriteLine($"count: {next()}");
