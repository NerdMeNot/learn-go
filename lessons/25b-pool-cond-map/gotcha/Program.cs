using System.Buffers;
using System.Text;

var first = Greeting("ana");
var second = Greeting("bo");
Console.WriteLine(Encoding.UTF8.GetString(first));
Console.WriteLine(Encoding.UTF8.GetString(second));

static ArraySegment<byte> Greeting(string name)
{
    byte[] buf = ArrayPool<byte>.Shared.Rent(64);
    int n = Encoding.UTF8.GetBytes($"hello, {name}", buf);
    ArrayPool<byte>.Shared.Return(buf);      // back in the pool...
    return new ArraySegment<byte>(buf, 0, n); // ...and a view of its bytes, without a copy
}
