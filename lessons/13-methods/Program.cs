var boiling = new Celsius(100);
Console.WriteLine($"boiling: {boiling.Fahrenheit()}");

var c = new Counter("visits");
c.Add(2);
c.Add(3);
Console.WriteLine($"counter: {c.Describe()}");

readonly record struct Celsius(double Degrees)
{
    public double Fahrenheit() => Degrees * 9 / 5 + 32;
}

class Counter(string name)
{
    int n;
    public string Describe() => $"{name}={n}";
    public void Add(int k) => n += k; // this is always a reference to the object
}
