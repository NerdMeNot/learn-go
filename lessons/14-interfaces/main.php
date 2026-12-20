<?php
interface Shape
{
    public function area(): float;
}

// PHP needs "implements Shape" for the type check in total() to pass.
final class Rect implements Shape
{
    public function __construct(private float $w, private float $h) {}
    public function area(): float { return $this->w * $this->h; }
}

final class Circle implements Shape
{
    public function __construct(private float $r) {}
    public function area(): float { return M_PI * $this->r * $this->r; }
}

/** @param Shape[] $shapes */
function total(array $shapes): float
{
    return array_sum(array_map(fn(Shape $s) => $s->area(), $shapes));
}

$shapes = [new Rect(3, 4), new Circle(1)];
foreach ($shapes as $s) {
    printf("area: %.2f\n", $s->area());
}
printf("total: %.2f\n", total($shapes));
