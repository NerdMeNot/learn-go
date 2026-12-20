var cart = new Cart();
cart.Add(12);
cart.Add(3);
Console.WriteLine($"items: {cart.Items} total: {cart.Total}");

// A struct, like Go's: a value type, copied on assignment.
struct Cart
{
    public int Items;
    public int Total;

    public void Add(int price)
    {
        Items++;
        Total += price;
    }
}
