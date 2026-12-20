using System.Net;
using System.Net.Sockets;
using System.Text;
using System.Text.RegularExpressions;

// HttpListener needs a port named up front; ask the OS for a free one.
var probe = new TcpListener(IPAddress.Loopback, 0);
probe.Start();
int port = ((IPEndPoint)probe.LocalEndpoint).Port;
probe.Stop();

var listener = new HttpListener();
listener.Prefixes.Add($"http://127.0.0.1:{port}/");
listener.Start();
string[] paths = ["/hello/ana", "/bye"];

var server = Task.Run(async () =>
{
    foreach (var _ in paths)
    {
        var ctx = await listener.GetContextAsync();
        var m = Regex.Match(ctx.Request.Url!.AbsolutePath, "^/hello/([^/]+)$");
        bool ok = ctx.Request.HttpMethod == "GET" && m.Success;
        ctx.Response.StatusCode = ok ? 200 : 404;
        ctx.Response.OutputStream.Write(Encoding.UTF8.GetBytes(ok ? $"hello, {m.Groups[1]}\n" : "404 page not found\n"));
        ctx.Response.Close();
    }
});

using var client = new HttpClient { Timeout = TimeSpan.FromSeconds(5) };
foreach (var path in paths)
{
    var resp = await client.GetAsync($"http://127.0.0.1:{port}{path}");
    var body = await resp.Content.ReadAsStringAsync();
    Console.WriteLine($"{path} -> {(int)resp.StatusCode} {body.Replace("\n", "\\n")}");
}
await server;
listener.Stop();
