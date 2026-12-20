// A leak check: start a watcher, cancel it, see whether its task has finished.
var cts = new CancellationTokenSource();
var events = System.Threading.Channels.Channel.CreateUnbounded<string>();
var watcher = Task.Run(async () =>
{
    try { while (true) await events.Reader.ReadAsync(cts.Token); }
    catch (OperationCanceledException) { }
});
await Task.Delay(10); // let the watcher start waiting
cts.Cancel(); // the watcher returns: nothing leaks
Console.WriteLine($"leaked tasks: {(watcher.IsCompleted ? 0 : 1)}");
await watcher;
