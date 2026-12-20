<?php
final class User
{
    public function __construct(public string $name, public int $age, public array $tags = [])
    {
    }
}

$body = '{"name": "Ana", "age": 30, "tags": ["admin", "dev"]}';

$data = json_decode($body, true, flags: JSON_THROW_ON_ERROR);
$u = new User(...$data);
echo "decoded: User {$u->name}, {$u->age}, [", implode(", ", $u->tags), "]\n";
echo "next year: ", $u->age + 1, "\n";

$u->age++;
echo "encoded: ", json_encode($u), "\n";
