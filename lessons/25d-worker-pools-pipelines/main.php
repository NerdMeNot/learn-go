<?php
// PHP's standard build has no threads: the calls run one after another.
$running = 0;
$most = 0;
$shout = function (string $word) use (&$running, &$most): string {
    $running++;
    $most = max($most, $running);
    usleep(strlen($word) * 10000); // the slow part
    $running--;
    return strtoupper($word);
};

$words = ["pipelines", "go", "worker", "fan", "out", "in"];
echo "[", implode(" ", array_map($shout, $words)), "]\n";
echo "calls at once, at most: $most\n";
