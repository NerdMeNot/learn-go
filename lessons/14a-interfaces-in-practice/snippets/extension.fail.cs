using System.Text;

var sb = new StringBuilder();
sb.WriteString("an extension method works\n");
Report(sb); // but StringBuilder still is not an ILineWriter

static void Report(ILineWriter w) => w.WriteString("1. plug\n");

interface ILineWriter
{
    void WriteString(string s);
}

static class Extensions
{
    public static void WriteString(this StringBuilder sb, string s) => sb.Append(s);
}
