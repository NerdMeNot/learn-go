<?php
interface Setter
{
    public function set(string $s): void;
}

final class Celsius implements Setter
{
    public float $value = 0.0;

    public function set(string $s): void
    {
        $this->value = (float) $s;
    }
}

// PHP passes the class name, and new $class() makes each object.
/** @param class-string<Setter> $class */
function parseAll(string $class, array $xs): array
{
    return array_map(function (string $s) use ($class) {
        $o = new $class();
        $o->set($s);
        return $o;
    }, $xs);
}

echo json_encode(array_map(fn($c) => $c->value, parseAll(Celsius::class, ["21.5", "19"]))), "\n";
