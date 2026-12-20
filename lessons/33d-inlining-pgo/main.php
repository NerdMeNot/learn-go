<?php
// PHP has no inlining you can ask for or see. Each new Point is a heap object, freed the
// moment its last reference goes (reference counting), so the memory in use stays flat.
final class Point
{
    public function __construct(public int $x, public int $y) {}
}

function newPoint(int $x, int $y): Point
{
    return new Point($x, $y);
}

$before = memory_get_usage();
$sum = 0;
for ($i = 0; $i < 1000; $i++) {
    $p = newPoint($i, 2);
    $sum += $p->x + $p->y;
}
unset($p);
echo "sum: $sum\n";
echo "memory in use grew: ", var_export(memory_get_usage() > $before, true), "\n";
