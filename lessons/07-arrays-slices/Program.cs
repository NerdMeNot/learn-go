int[] week = new int[7]; // fixed length, but not part of the type
week[0] = 3;
Console.WriteLine($"week: [{string.Join(", ", week)}] len: {week.Length}");

var scores = new List<int> { 90, 85, 77 };
scores.Add(60);
Console.WriteLine($"scores: [{string.Join(", ", scores)}] len: {scores.Count}");
Console.WriteLine($"first two: [{string.Join(", ", scores.GetRange(0, 2))}]");
Console.WriteLine($"last: {scores[^1]}");

int total = 0;
foreach (int s in scores)
{
    total += s;
}
Console.WriteLine($"total: {total}");
