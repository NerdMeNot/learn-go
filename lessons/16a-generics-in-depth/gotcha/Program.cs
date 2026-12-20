using System;
using System.Collections.Generic;
using System.Linq;

// The new() constraint promises a parameterless constructor, so new T() works.
static List<T> ParseAll<T>(IEnumerable<string> xs) where T : ISetter, new()
{
    var output = new List<T>();
    foreach (var s in xs)
    {
        var t = new T();
        t.Set(s);
        output.Add(t);
    }
    return output;
}

Console.WriteLine(string.Join(" ", ParseAll<Celsius>(["21.5", "19"]).Select(c => c.Value)));

interface ISetter
{
    void Set(string s);
}

class Celsius : ISetter
{
    public double Value;
    public void Set(string s) => Value = double.Parse(s, System.Globalization.CultureInfo.InvariantCulture);
}
