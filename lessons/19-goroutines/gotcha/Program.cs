static void SaveReport(int total)
{
    Thread.Sleep(500); // stands in for slow work
    Console.WriteLine($"saved report: total {total}");
}

int total = new[] { 3, 4, 5 }.Sum();
_ = Task.Run(() => SaveReport(total)); // save in the background
Console.WriteLine($"total: {total}");
