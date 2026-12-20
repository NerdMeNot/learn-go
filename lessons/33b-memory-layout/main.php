<?php
// PHP objects store each property in a 16-byte zval, whatever its type: order doesn't matter.
final class Loose { public bool $active = false; public int $id = 0; public bool $admin = false; }
final class Tight { public int $id = 0; public bool $active = false; public bool $admin = false; }

function bytesFor(string $class): int
{
    $before = memory_get_usage();
    $object = new $class();
    $bytes = memory_get_usage() - $before;
    unset($object);
    return $bytes;
}

bytesFor(Loose::class); // warm up: the first object of a class can cost extra
bytesFor(Tight::class);
echo "Loose: ", bytesFor(Loose::class), " bytes\n";
echo "Tight: ", bytesFor(Tight::class), " bytes\n";
