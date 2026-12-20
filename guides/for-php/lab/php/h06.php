<?php
class User
{
    public function __construct(public string $name, public int $age) {}
}

$users = [new User('ana', 31), new User('bob', 40)];
foreach ($users as $u) {
    $u->age++; // $u is a handle to the same object
}
echo json_encode($users), "\n";

$rows = [['name' => 'ana', 'age' => 31]];
foreach ($rows as $r) {
    $r['age']++; // an array element is copied, as in Go
}
echo json_encode($rows), "\n";
