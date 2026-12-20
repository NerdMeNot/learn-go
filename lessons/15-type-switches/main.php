<?php
function describe(mixed $v): string
{
    return match (true) {
        $v === null => "nothing",
        is_int($v) => sprintf("int %d, doubled %d", $v, $v * 2),
        is_string($v) => sprintf('string "%s", %d bytes', $v, strlen($v)),
        is_array($v) => sprintf("slice of %d ints", count($v)),
        default => "something else: $v",
    };
}

foreach ([42, "héllo", [1, 2, 3], null, 2.5] as $v) {
    echo describe($v), "\n";
}

$v = "hi";
echo "string? ", is_string($v) ? $v : "", " ", is_string($v) ? "true" : "false", "\n";
echo "int? ", is_int($v) ? $v : 0, " ", is_int($v) ? "true" : "false", "\n";
