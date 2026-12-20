<?php
function scale(int ...$scores): array
{
    $top = max($scores);
    foreach ($scores as $i => $s) {
        $scores[$i] = intdiv($s * 100, $top);
    }
    return $scores;
}

$raw = [30, 45, 60];
$pct = scale(...$raw);
echo "pct: [" . implode(" ", $pct) . "]\n";
echo "raw: [" . implode(" ", $raw) . "]\n";
