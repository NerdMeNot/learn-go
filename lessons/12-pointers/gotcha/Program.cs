var users = new List<User> { new("ana", 30), new("bo", 25) };
Console.WriteLine($"ana is {Find(users, "ana").Age}");
Console.WriteLine($"cy is {Find(users, "cy").Age}");

static User? Find(List<User> users, string name) => users.Find(u => u.Name == name);

record User(string Name, int Age);
