<?php
// An included file runs from top to bottom. $base has to come first:
// reading it before its line gives a warning and null.
function trace(string $name, int $v): int
{
    echo "set $name = $v\n";
    return $v;
}

$base = trace("base", 21);
$total = trace("total", $base * 2);

// Top-level code plays the part of Go's init.
echo "init: total is $total\n";

function main(int $total): void
{
    echo "main: total is $total\n";
}

main($total);
