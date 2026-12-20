var s = new Sharder(4);
Console.WriteLine($"shard: {s.Shard(10)}");
var c = new Cache();
Console.WriteLine($"shard: {c.Sharder.Shard(10)}");

// A struct, like a Go struct: it always has a zero value, whatever its constructors say.
struct Sharder
{
    private readonly int n;

    public Sharder(int n)
    {
        if (n < 1) throw new ArgumentException("sharder: need at least one shard");
        this.n = n;
    }

    public int Shard(int key) => key % n;
}

class Cache
{
    public Sharder Sharder; // never assigned: default(Sharder), with n == 0
}
