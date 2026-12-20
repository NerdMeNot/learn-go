var tree = new Tree(4, new Tree(2, new Tree(1), new Tree(3)), new Tree(6, new Tree(5), new Tree(7)));
foreach (var v in tree.All())
{
    if (v > 2) break;
    Console.WriteLine($"v: {v}");
}
Console.WriteLine("done");

record Tree(int Val, Tree? Left = null, Tree? Right = null)
{
    public IEnumerable<int> All()
    {
        if (Left != null) foreach (var v in Left.All()) yield return v;
        yield return Val;
        if (Right != null) foreach (var v in Right.All()) yield return v;
    }
}
