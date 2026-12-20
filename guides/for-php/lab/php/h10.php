<?php
function numbers(): Generator
{
    for ($n = 0; ; $n++) {
        yield $n;
    }
}

$refs = [];
function first_even(array &$refs): int
{
    $gen = numbers();
    $refs[] = WeakReference::create($gen);
    foreach ($gen as $n) {
        if ($n > 0 && $n % 2 === 0) {
            return $n; // the generator is left unfinished
        }
    }
    return -1;
}

for ($i = 0; $i < 3; $i++) {
    echo first_even($refs), "\n";
}
$alive = count(array_filter($refs, fn($r) => $r->get() !== null));
echo "generators still alive: $alive\n";
