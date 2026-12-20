<?php
$week = array_fill(0, 7, 0); // PHP arrays always grow; this one just starts with 7
$week[0] = 3;
echo "week: " . json_encode($week) . " len: " . count($week) . "\n";

$scores = [90, 85, 77];
$scores[] = 60;
echo "scores: " . json_encode($scores) . " len: " . count($scores) . "\n";
echo "first two: " . json_encode(array_slice($scores, 0, 2)) . "\n";
echo "last: " . $scores[count($scores) - 1] . "\n";

$total = 0;
foreach ($scores as $s) {
    $total += $s;
}
echo "total: $total\n";
