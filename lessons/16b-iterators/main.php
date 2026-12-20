<?php
function fib(): Generator {
    [$a, $b] = [0, 1];
    while (true) {
        yield $a;
        [$a, $b] = [$b, $a + $b];
    }
}

$small = [];
foreach (fib() as $n) {
    if ($n > 50) break;
    $small[] = $n;
}
echo "under 50: [" . implode(" ", $small) . "]\n";

$steps = ["mix", "bake", "eat"];
foreach (array_reverse($steps, true) as $i => $s) {
    echo "undo $i $s\n";
}
