static string Show(List<string> a) => $"[{string.Join(", ", a)}]";

var queue = new List<string>();
queue.AddRange(["a", "b", "c"]);
Console.WriteLine($"queue: {Show(queue)} len: {queue.Count}");

var next = queue[0];
queue.RemoveAt(0); // drop the first element
Console.WriteLine($"next: {next} rest: {Show(queue)}");

List<string> more = ["d", "e"];
queue.AddRange(more);
Console.WriteLine($"queue: {Show(queue)}");

var backup = new List<string>(queue);
queue[0] = "B";
Console.WriteLine($"queue: {Show(queue)} backup: {Show(backup)}");

queue.RemoveAt(1);
Console.WriteLine($"after delete: {Show(queue)}");
