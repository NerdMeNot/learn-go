var t = new Celsius(21.5);
Console.WriteLine("now: " + t);

record Celsius(double Value)
{
    public override string ToString() => this + "°C";
}
