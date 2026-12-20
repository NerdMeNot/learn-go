using System.Net;
using System.Net.Sockets;
using System.Text;

// A free port for HttpListener, which cannot pick one itself.
var probe = new TcpListener(IPAddress.Loopback, 0);
probe.Start();
int port = ((IPEndPoint)probe.LocalEndpoint).Port;
probe.Stop();

var listener = new HttpListener();
listener.Prefixes.Add($"http://127.0.0.1:{port}/");
listener.Start();

var server = Task.Run(async () =>
{
    var ctx = await listener.GetContextAsync();
    var res = ctx.Response;
    if (ctx.Request.Headers["Authorization"] != "Bearer secret-token")
    {
        res.StatusCode = 401;
        res.OutputStream.Write(Encoding.UTF8.GetBytes("unauthorized\n"));
    }
    res.OutputStream.Write(Encoding.UTF8.GetBytes("balance: 1024.50\n"));
    res.Close();
});

using var client = new HttpClient();
var resp = await client.GetAsync($"http://127.0.0.1:{port}/");
Console.WriteLine($"status: {(int)resp.StatusCode}");
Console.WriteLine($"body: {(await resp.Content.ReadAsStringAsync()).Replace("\n", "\\n")}");
await server;
listener.Stop();
