// Moq and NSubstitute are the usual tools; they are packages, so the spy is a class here.
static void Welcome(IMailer mailer, IEnumerable<string> users)
{
    foreach (var u in users) mailer.Send(u, "Welcome!");
}

var spy = new SpyMailer();
Welcome(spy, ["ana@example.com", "bo@example.com"]);
if (!spy.Sent.SequenceEqual(["ana@example.com", "bo@example.com"])) throw new Exception("wrong calls");
Console.WriteLine($"ok: sent to {string.Join(", ", spy.Sent)}");

interface IMailer
{
    void Send(string to, string subject);
}

class SpyMailer : IMailer
{
    public List<string> Sent { get; } = [];
    public void Send(string to, string subject) => Sent.Add(to);
}
