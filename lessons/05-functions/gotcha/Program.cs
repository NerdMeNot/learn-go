int[] Scale(params int[] scores)
{
    int top = scores.Max();
    for (int i = 0; i < scores.Length; i++) scores[i] = scores[i] * 100 / top;
    return scores;
}

int[] raw = [30, 45, 60];
int[] pct = Scale(raw);
Console.WriteLine($"pct: [{string.Join(", ", pct)}]");
Console.WriteLine($"raw: [{string.Join(", ", raw)}]");
