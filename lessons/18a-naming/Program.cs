using System.Text;

var s = new Store();
var a = s.Find(7);
a.Owner = "Ana";
Console.WriteLine($"owner: {a.Owner}");
try
{
    a.Owner = "Anastasia Konstantinova";
}
catch (ArgumentException e)
{
    Console.WriteLine($"too long: {e.Message}");
}
try
{
    s.Find(8);
}
catch (AccountNotFoundException e)
{
    Console.WriteLine($"error: {e.Message}");
    Console.WriteLine($"not found? {e is AccountNotFoundException}");
}

class AccountNotFoundException(string message) : Exception(message);

class Account(int id)
{
    const int MaxOwnerLen = 20; // PascalCase constants in C#

    private string owner = "";
    public int Id { get; } = id;

    public string Owner // a property: get and set, no Get or Set in the name
    {
        get => owner;
        set
        {
            if (Encoding.UTF8.GetByteCount(value) > MaxOwnerLen)
                throw new ArgumentException($"owner \"{value}\": longer than {MaxOwnerLen} bytes");
            owner = value;
        }
    }
}

class Store
{
    private readonly Dictionary<int, Account> byId = new() { [7] = new Account(7) };

    public Account Find(int id) =>
        byId.TryGetValue(id, out var a) ? a : throw new AccountNotFoundException($"find {id}: account not found");
}
