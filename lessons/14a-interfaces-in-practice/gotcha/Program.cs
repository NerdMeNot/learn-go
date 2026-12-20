using System.Text;

var w = new Response();
LogStatus(Events)(w);
Console.WriteLine($"flushed: {w.Flushed.ToString().ToLower()}");

static void Events(IWriter w)
{
    w.Write("event: 1\n");
    if (w is IFlusher f) f.Flush();
}

static Action<IWriter> LogStatus(Action<IWriter> handler) => w =>
{
    var rec = new StatusRecorder(w);
    handler(rec);
    Console.WriteLine($"status: {rec.Status}");
};

interface IWriter { void Write(string s); }
interface IFlusher { void Flush(); }

class Response : IWriter, IFlusher
{
    public StringBuilder Body = new();
    public bool Flushed;
    public void Write(string s) => Body.Append(s);
    public void Flush() => Flushed = true;
}

// Wraps an IWriter to remember the status code.
class StatusRecorder(IWriter w) : IWriter
{
    public int Status = 200;
    public void Write(string s) => w.Write(s);
    public void WriteHeader(int code) => Status = code;
}
