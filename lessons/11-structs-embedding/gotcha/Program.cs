var users = new[] { new User { Name = "ana" }, new User { Name = "bo" } };
foreach (var u in users)
{
    u.Active = true;
}
Console.WriteLine(string.Join(", ", users));

struct User
{
    public string Name;
    public bool Active;
    public override string ToString() => $"{{{Name} {Active}}}";
}
