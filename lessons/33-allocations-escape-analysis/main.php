<?php
final class Point
{
    public function __construct(public int $x, public int $y) {}
}

function newPoint(int $x, int $y): Point { return new Point($x, $y); }

$n = 7;
$kept = []; // outlives every call

$before = memory_get_usage();
for ($i = 0; $i < 100_000; $i++) {
    $p = newPoint($n, $n); // used and dropped: freed by its reference count
    $n = $p->x + $p->y - $n;
}
unset($p);
echo "bytes still in use per call:\n";
echo "  used and dropped: ", intdiv(memory_get_usage() - $before, 100_000), "\n";

$before = memory_get_usage();
for ($i = 0; $i < 100_000; $i++) {
    $kept[] = newPoint($n, $n);
}
echo "  stored in an array, 40 or more: ", var_export(intdiv(memory_get_usage() - $before, 100_000) >= 40, true), "\n";
