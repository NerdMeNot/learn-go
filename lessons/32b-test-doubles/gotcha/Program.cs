static void Welcome(IMailer m, IEnumerable<string> users)
{
    foreach (var u in users) m.Send(u, "Welcome!");
}

var spy = new SpyMailer(); // a class: Welcome gets a reference to the same object
Welcome(spy, ["ana@example.com", "bo@example.com"]);
Console.WriteLine($"mails sent: {spy.Sent.Count}");

interface IMailer
{
    void Send(string to, string subject);
}

class SpyMailer : IMailer
{
    public List<string> Sent { get; } = [];
    public void Send(string to, string subject) => Sent.Add(to);
}
