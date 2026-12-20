<?php
final class Celsius
{
    public function __construct(public readonly float $degrees) {}

    public function fahrenheit(): float
    {
        return $this->degrees * 9 / 5 + 32;
    }
}

final class Counter
{
    public int $n = 0;

    public function __construct(public readonly string $name) {}

    public function describe(): string
    {
        return "{$this->name}={$this->n}";
    }

    public function add(int $k): void
    {
        $this->n += $k; // objects are handles: this changes the caller's object
    }
}

$boiling = new Celsius(100);
echo "boiling: ", $boiling->fahrenheit(), "\n";

$c = new Counter("visits");
$c->add(2);
$c->add(3);
echo "counter: ", $c->describe(), "\n";
