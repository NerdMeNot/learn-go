var s = new Server("localhost:8080");
Console.WriteLine($"server: {s.Addr} {s.Timeout.TotalSeconds}s");

try
{
    new Server("", timeout: TimeSpan.FromSeconds(5)); // a named argument
}
catch (ArgumentException e)
{
    Console.WriteLine($"error: {e.Message}");
}

var b = new System.Text.StringBuilder(); // a constructor call
b.Append("made by a constructor, ");
b.Append("ready");
Console.WriteLine(b);

class Server
{
    public string Addr { get; }
    public TimeSpan Timeout { get; }

    // An optional parameter needs a compile-time constant, so null stands for "default".
    public Server(string addr, TimeSpan? timeout = null)
    {
        if (addr == "") throw new ArgumentException("server: empty address");
        Addr = addr;
        Timeout = timeout ?? TimeSpan.FromSeconds(30);
    }
}
