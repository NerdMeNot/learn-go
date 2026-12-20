foreach (var name in new[] { "Ana Lima", "José Álvarez", "Zoë" })
{
    Console.WriteLine(Shorten(name, 4));
}

static string Shorten(string s, int n) => s.Length <= n ? s : s[..n] + "…";
