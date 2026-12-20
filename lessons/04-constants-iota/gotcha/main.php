<?php
enum Role: int {
    case Admin = 0;
    case Editor = 1;
    case Viewer = 2;
}

class User {
    public Role $role;
    public function __construct(public string $name) {} // the role is set later
}

$u = new User("guest");
if ($u->role === Role::Admin) {
    echo $u->name, " can delete everything\n";
} else {
    echo $u->name, " has limited access\n";
}
