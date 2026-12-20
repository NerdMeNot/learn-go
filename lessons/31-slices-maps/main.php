<?php
$players = [['cy', 70], ['ana', 90], ['bo', 70], ['di', 85]];
// Highest score first; equal scores by name.
usort($players, fn($a, $b) => [$b[1], $a[0]] <=> [$a[1], $b[0]]);
echo "ranked: ", implode(' ', array_map(fn($p) => "$p[0]:$p[1]", $players)), PHP_EOL;

$scores = [70, 90, 70, 85];
sort($scores);
echo "sorted: ", implode(' ', $scores), PHP_EOL;
// No binary search in the standard library; array_search scans.
echo "85 at index ", array_search(85, $scores), PHP_EOL;
echo "has 100? ", var_export(in_array(100, $scores), true), PHP_EOL;
echo "min, max: ", min($scores), " ", max($scores), PHP_EOL;
echo "unique: ", implode(' ', array_unique($scores)), PHP_EOL;

$ages = ['cy' => 41, 'ana' => 30, 'bo' => 25];
ksort($ages);
echo "keys: ", implode(' ', array_keys($ages)), PHP_EOL;
