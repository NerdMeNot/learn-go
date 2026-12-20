<?php
class Point
{
    public function __construct(public int $x, public int $y) {}
}

$p = new Point(1, 2);
$q = clone $p; // a copy; $q = $p would share one object
$q->x = 10;

echo "p: {$p->x} {$p->y}\n";
echo "q: {$q->x} {$q->y}\n";
echo "p == new Point(1, 2): " . var_export($p == new Point(1, 2), true) . "\n";
