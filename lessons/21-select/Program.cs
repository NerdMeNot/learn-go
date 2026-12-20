async Task<string> Fetch(string mirror, int delayMs)
{
    await Task.Delay(delayMs);
    return mirror;
}

var a = Fetch("mirror-a", 300);
var b = Fetch("mirror-b", 30);
var first = await Task.WhenAny(a, b, Task.Delay(150));
Console.WriteLine(first == a || first == b
    ? $"first answer: {((Task<string>)first).Result}"
    : "no answer in 150ms");

var c = Fetch("mirror-c", 500);
Console.WriteLine(await Task.WhenAny(c, Task.Delay(150)) == c
    ? $"answer: {c.Result}"
    : "mirror-c: no answer in 150ms");
