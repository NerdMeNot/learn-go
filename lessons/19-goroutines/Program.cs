// Stands in for slow work, such as fetching a page.
static async Task<int> WordCount(string text)
{
    await Task.Delay(50);
    return text.Split(' ', StringSplitOptions.RemoveEmptyEntries).Length;
}

string[] pages = ["go is fun", "goroutines are cheap", "a channel connects goroutines"];
int[] counts = await Task.WhenAll(pages.Select(WordCount)); // wait for all of them

for (int i = 0; i < counts.Length; i++)
{
    Console.WriteLine($"page {i}: {counts[i]} words");
}
