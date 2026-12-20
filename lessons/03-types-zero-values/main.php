<?php
// PHP has no declaration without a value; a typed property must be given one.
class Totals {
    public int $count = 0;
    public float $price = 0.0;
    public string $name = "";
    public bool $done = false;
}
$t = new Totals();
echo "count={$t->count} price={$t->price} name=\"{$t->name}\" done=" . var_export($t->done, true) . "\n";

$n = 7;
$half = $n / 2; // / gives a float when the division is not exact
echo "half: $half\n";
echo "back to int: " . (int)$half . "\n";
echo "as text: " . $n . " items\n"; // . converts the int for you
