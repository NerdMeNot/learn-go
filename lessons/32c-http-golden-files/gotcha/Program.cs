using System.Net;
using System.Text;

var listener = new HttpListener();
listener.Prefixes.Add("http://127.0.0.1:5125/");
listener.Start();
var serve = Task.Run(async () =>
{
    var ctx = await listener.GetContextAsync();
    var body = Encoding.UTF8.GetBytes("{\"greeting\":\"hello\"}");
    ctx.Response.OutputStream.Write(body);
    try
    {
        ctx.Response.ContentType = "application/json"; // after the body
    }
    catch (Exception e)
    {
        Console.WriteLine("handler: " + e.GetType().Name + ": " + e.Message);
    }
    ctx.Response.Close();
});
using var client = new HttpClient();
var res = await client.GetAsync("http://127.0.0.1:5125/");
Console.WriteLine("client gets Content-Type: " + (res.Content.Headers.ContentType?.ToString() ?? "(none)"));
await serve;
listener.Stop();
