<?php
class User
{
    public function __construct(public string $name) {}
}

$users = ['ana' => new User('ana')];

function find(string $name): ?User
{
    global $users;
    return $users[$name] ?? null;
}

echo find('ana')->name, "\n";
var_dump(find('bob')?->name); // nullsafe: null
echo find('bob')->name, "\n"; // a warning, and the script goes on
echo "still running\n";
