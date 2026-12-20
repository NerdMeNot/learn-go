List<string> path = ["home", "ana"];
path.Add("docs");

List<string> photos = [.. path, "photos"]; // a new list
List<string> music = [.. path, "music"];

Console.WriteLine($"photos: [{string.Join(" ", photos)}]");
Console.WriteLine($"music: [{string.Join(" ", music)}]");
