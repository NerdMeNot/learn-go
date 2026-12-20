var t = new Temp(21.5);
Console.WriteLine($"temperature: {t}");

class Temp(double celsius)
{
    // Go's name for this method, marked as an override of object.ToString.
    public override string String() => $"{celsius:F1}°C";
}
