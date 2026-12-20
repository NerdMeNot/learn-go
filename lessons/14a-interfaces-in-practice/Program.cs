using System.Text;

string[] items = ["plug", "socket"];

// Console.Out and a StringWriter are both TextWriters, but neither is an
// ILineWriter: an adapter class has to say `: ILineWriter` for them.
Report(new TextWriterAdapter(Console.Out), items);

var sw = new StringWriter();
Report(new TextWriterAdapter(sw), items);
Console.WriteLine($"StringWriter holds \"{sw.ToString().Replace("\n", "\\n")}\"");

static void Report(ILineWriter w, string[] items)
{
    for (int i = 0; i < items.Length; i++)
        w.WriteString($"{i + 1}. {items[i]}\n");
}

// Nominal: a class fits only if it declares `: ILineWriter`.
interface ILineWriter
{
    void WriteString(string s);
}

class TextWriterAdapter(TextWriter w) : ILineWriter
{
    public void WriteString(string s) => w.Write(s);
}
