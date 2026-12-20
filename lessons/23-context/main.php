<?php
// PHP has no built-in cancellation, so the deadline is passed in and checked.
function fetch(float $deadline, string $name, float $took): string
{
    $end = microtime(true) + $took;
    while (microtime(true) < $end) {
        if (microtime(true) >= $deadline) {
            throw new RuntimeException("deadline exceeded");
        }
        usleep(5000);
    }
    return "$name: done";
}

$deadline = microtime(true) + 0.1;
foreach ([["fast", 0.01], ["slow", 0.5]] as [$name, $took]) {
    try {
        echo fetch($deadline, $name, $took), "\n";
    } catch (RuntimeException $e) {
        echo "$name: ", $e->getMessage(), "\n";
    }
}
