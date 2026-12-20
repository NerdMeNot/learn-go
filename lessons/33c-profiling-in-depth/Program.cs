using System.Diagnostics;

// .NET's profilers (dotnet-trace, dotnet-counters, Visual Studio's) run outside the program
// and are installed separately. A Stopwatch around each part of the work is what is left.
static bool IsPrime(int n)
{
    for (int d = 2; d * d <= n; d++) if (n % d == 0) return false;
    return n >= 2;
}

static int CountPrimes(int limit)
{
    int count = 0;
    for (int n = 0; n < limit; n++) if (IsPrime(n)) count++;
    return count;
}

var sw = Stopwatch.StartNew();
int primes = CountPrimes(3_000_000);
var counting = sw.Elapsed;
sw.Restart();
string text = $"primes below 3,000,000: {primes}";
var printing = sw.Elapsed;
Console.WriteLine(text);
Console.WriteLine($"counting took more than 80% of the time: {counting / (counting + printing) > 0.8}");
