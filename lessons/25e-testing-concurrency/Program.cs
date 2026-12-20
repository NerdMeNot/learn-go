// .NET 8's TimeProvider is the clock to pass in; the FakeTimeProvider that tests usually
// use is a NuGet package (Microsoft.Extensions.TimeProvider.Testing), so a small one here.
var clock = new ManualClock();
var c = new Cache(TimeSpan.FromMinutes(10), clock);
c.Set("session", "ana");
clock.Advance(TimeSpan.FromMinutes(10));
if (c.Get("session") != "ana") throw new Exception("expired too early");
clock.Advance(TimeSpan.FromTicks(1));
if (c.Get("session") != null) throw new Exception("still there after its ttl");
Console.WriteLine("ok: cache expiry");

class Cache(TimeSpan ttl, TimeProvider clock)
{
    private readonly Dictionary<string, (string Value, DateTimeOffset Expires)> data = new();
    public void Set(string key, string value) => data[key] = (value, clock.GetUtcNow() + ttl);
    public string? Get(string key) =>
        data.TryGetValue(key, out var e) && clock.GetUtcNow() <= e.Expires ? e.Value : null;
}

class ManualClock : TimeProvider
{
    private DateTimeOffset now = DateTimeOffset.UnixEpoch;
    public override DateTimeOffset GetUtcNow() => now;
    public void Advance(TimeSpan by) => now += by;
}
