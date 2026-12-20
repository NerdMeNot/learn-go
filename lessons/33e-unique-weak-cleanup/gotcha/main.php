<?php
final class Handle
{
    public static int $cleaned = 0;

    public function __construct(public string $name) {}

    public function __destruct()
    {
        self::$cleaned++; // runs when the last reference goes
    }
}

$registry = []; // every open handle, for a debug page

function openHandle(array &$registry, string $name): Handle
{
    $h = new Handle($name);
    $registry[$name] = $h;
    return $h;
}

foreach (["a", "b", "c"] as $name) {
    openHandle($registry, $name); // used and dropped at once
}
gc_collect_cycles();
echo "handles cleaned up: ", Handle::$cleaned, " of 3\n";
echo "still in the registry: ", count($registry), "\n";
