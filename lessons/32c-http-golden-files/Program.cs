using System.Net;
using System.Text;
using System.Text.Json;

// .NET's HttpListener on a local port and HttpClient: a real round trip, as Go's
// httptest.NewServer gives. (ASP.NET Core's TestServer is the usual tool.)
void Greet(HttpListenerContext ctx)
{
    var name = ctx.Request.QueryString["name"] ?? "";
    byte[] body;
    if (name == "")
    {
        ctx.Response.StatusCode = 400;
        body = Encoding.UTF8.GetBytes("name is required\n");
    }
    else
    {
        ctx.Response.ContentType = "application/json";
        body = JsonSerializer.SerializeToUtf8Bytes(new { greeting = "hello, " + name });
    }
    ctx.Response.OutputStream.Write(body);
    ctx.Response.Close();
}

void Check(string name, bool ok) => Console.WriteLine((ok ? "ok" : "FAIL") + ": " + name);

var listener = new HttpListener();
listener.Prefixes.Add("http://127.0.0.1:5124/");
listener.Start();
_ = Task.Run(async () => { while (true) Greet(await listener.GetContextAsync()); });
using var client = new HttpClient();

var res = await client.GetAsync("http://127.0.0.1:5124/greet?name=Ada");
Check("greet status", res.StatusCode == HttpStatusCode.OK);
Check("greet content type", res.Content.Headers.ContentType?.MediaType == "application/json");
var doc = JsonDocument.Parse(await res.Content.ReadAsStringAsync());
Check("greet body", doc.RootElement.GetProperty("greeting").GetString() == "hello, Ada");

res = await client.GetAsync("http://127.0.0.1:5124/greet");
Check("no name", res.StatusCode == HttpStatusCode.BadRequest);
listener.Stop();
