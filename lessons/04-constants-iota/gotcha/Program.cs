var u = new User { Name = "guest" }; // the role is set later, after sign-up
if (u.Role == Role.Admin)
{
    Console.WriteLine($"{u.Name} can delete everything");
}
else
{
    Console.WriteLine($"{u.Name} has limited access");
}

enum Role { Admin, Editor, Viewer }

class User
{
    public string Name = "";
    public Role Role;
}
