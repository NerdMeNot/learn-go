var team = new List<string> { "ana", "bo", "cy", "di" };
var rota = new List<string>(team); // a copy; team.RemoveAt(1) would change team
rota.RemoveAt(1);
Console.WriteLine($"rota: [{string.Join(", ", rota)}]");
Console.WriteLine($"team: [{string.Join(", ", team)}]");
