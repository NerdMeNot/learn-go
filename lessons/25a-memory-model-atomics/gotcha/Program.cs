using System.Linq;
using System.Threading;
using System.Threading.Tasks;

int over = 0; // 300 rounds, not 1000: a thread per task makes each round slower here
for (int round = 0; round < 300; round++)
{
    var limiter = new Limiter(100);
    long admitted = 0;
    int ready = 0; // the four handlers start together
    // LongRunning gives each task a thread of its own, so all four can spin at once.
    var handlers = Enumerable.Range(0, 4).Select(_ => Task.Factory.StartNew(() =>
    {
        Interlocked.Increment(ref ready);
        while (Volatile.Read(ref ready) < 4) Thread.SpinWait(1);
        for (int i = 0; i < 100; i++) if (limiter.Allow()) Interlocked.Increment(ref admitted);
    }, TaskCreationOptions.LongRunning)).ToArray();
    await Task.WhenAll(handlers);
    if (admitted > 100) over++;
}
Console.WriteLine($"rounds that let in more than 100 requests: {over} of 300");

class Limiter(long limit)
{
    long used;

    public bool Allow()
    {
        if (Interlocked.Read(ref used) < limit)
        {
            Interlocked.Increment(ref used);
            return true;
        }
        return false;
    }
}
