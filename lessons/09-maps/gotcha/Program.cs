var inv = new Inventory();
Console.WriteLine($"apples: {inv.counts.GetValueOrDefault("apple")}");
inv.counts["apple"] = 3;
Console.WriteLine($"apples: {inv.counts["apple"]}");

class Inventory
{
    public Dictionary<string, int> counts; // declared, never made
}
