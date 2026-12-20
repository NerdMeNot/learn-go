// Nullable reference types are on (the template's default). The compiler warns about
// u.Name; the program still builds, and the call throws when it runs.
User? u = Find("bo");
Console.WriteLine(u.Name);

static User? Find(string name) => name == "ana" ? new User("ana") : null;

record User(string Name);
