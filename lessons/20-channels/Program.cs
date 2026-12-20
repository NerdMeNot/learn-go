using System.Threading.Channels;

static async Task Produce(string text, ChannelWriter<string> output)
{
    foreach (var w in text.Split(' '))
    {
        await output.WriteAsync(w);
    }
    output.Complete(); // like close: readers finish once the channel is empty
}

// Capacity 0: a write waits for a reader, like Go's unbuffered channel.
var words = Channel.CreateBounded<string>(0);
_ = Task.Run(() => Produce("share memory by communicating", words.Writer));

await foreach (var w in words.Reader.ReadAllAsync())
{
    Console.WriteLine($"got: {w}");
}
Console.WriteLine($"after complete: TryRead = {words.Reader.TryRead(out _)}, Completion done = {words.Reader.Completion.IsCompleted}");
