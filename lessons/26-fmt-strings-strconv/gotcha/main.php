<?php
class Celsius
{
    public function __construct(private float $value) {}

    public function __toString(): string
    {
        return "{$this}°C";
    }
}

$t = new Celsius(21.5);
try {
    echo "now: $t\n";
} catch (Error $e) { // caught only to print one line instead of the whole trace
    echo get_class($e), ": ", $e->getMessage(), "\n";
    exit(255);
}
