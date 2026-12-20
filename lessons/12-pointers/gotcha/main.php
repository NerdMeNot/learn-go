<?php
class User
{
    public function __construct(public string $name, public int $age) {}
}

function find(array $users, string $name): ?User
{
    foreach ($users as $u) {
        if ($u->name === $name) {
            return $u;
        }
    }
    return null;
}

$users = [new User("ana", 30), new User("bo", 25)];
echo "ana is ", find($users, "ana")->age, "\n";
echo "cy is ", find($users, "cy")->age, "\n";
