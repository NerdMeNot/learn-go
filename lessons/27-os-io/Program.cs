File.WriteAllText("notes.txt", "buy milk\ncall ana\n\nfix bike\n");

var data = File.ReadAllBytes("notes.txt"); // the whole file at once
Console.WriteLine($"{data.Length} bytes, {data.Count(b => b == '\n')} lines");

var n = 0;
foreach (var line in File.ReadLines("notes.txt")) // or a line at a time
{
    n++;
    if (line != "") Console.WriteLine($"{n}: {line}");
}

try
{
    File.ReadAllText("missing.txt");
}
catch (FileNotFoundException e)
{
    Console.WriteLine(e.Message);
    Console.WriteLine("does not exist? True");
}
