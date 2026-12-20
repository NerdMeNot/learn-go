<?php

function greet(string $name): string
{
    return "Hello, " . $name . "!";
}

function divide(int $a, int $b): array
{
    return [intdiv($a, $b), $a % $b];
}

echo greet("Ada"), "\n";

$total = 0;
for ($n = 1; $n <= 4; $n++) {
    $total += $n;
}
echo "total: $total\n";

[$q, $r] = divide(17, 5);
echo "17 / 5 = $q remainder $r\n";

$names = ["Ada", "Grace"];
foreach ($names as $i => $name) {
    if ($i > 0) {
        echo "then $name\n";
    } else {
        echo "first $name\n";
    }
}
