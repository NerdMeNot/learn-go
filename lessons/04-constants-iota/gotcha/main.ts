enum Role {
  Admin,
  Editor,
  Viewer,
}

interface User {
  name: string;
  role: Role;
}

const u: User = { name: "guest" }; // the role is set later, after sign-up
if (u.role === Role.Admin) {
  console.log(u.name, "can delete everything");
} else {
  console.log(u.name, "has limited access");
}
