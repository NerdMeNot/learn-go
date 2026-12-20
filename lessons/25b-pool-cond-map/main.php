<?php
// Standard PHP has no threads, so nothing can wait for another thread to fill or
// empty a queue: work queues between processes live in Redis, a database or a
// message broker. The same items, put and taken in one process:
$items = [];
$sums = [0, 0];
for ($p = 0; $p < 2; $p++) {
    for ($i = 0; $i < 50; $i++) {
        $items[] = $p * 100 + $i;
    }
}
for ($c = 0; $c < 2; $c++) {
    for ($i = 0; $i < 50; $i++) {
        $sums[$c] += array_shift($items);
    }
}
echo "total of the 100 items: ", array_sum($sums), "\n";
echo "left in the queue: ", count($items), "\n";
