<?php
function divmod(int $a, int $b): array
{
    return [intdiv($a, $b), $a % $b]; // an array, taken apart by the caller
}

function sum(int ...$nums): int
{
    return array_sum($nums);
}

function counter(): Closure
{
    $count = 0;
    return function () use (&$count) {
        return ++$count;
    };
}

[$q, $r] = divmod(17, 5);
echo "17 / 5: $q remainder $r\n";

echo "sum: " . sum(1, 2, 3) . " " . sum() . "\n";
$nums = [4, 5, 6];
echo "sum of a slice: " . sum(...$nums) . "\n";

$shout = strtoupper(...); // a function is a value
echo "shout: " . $shout("go") . "\n";

$next = counter();
$next();
$next();
echo "count: " . $next() . "\n";
