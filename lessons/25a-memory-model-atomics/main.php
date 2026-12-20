<?php
// Standard PHP has no threads, so nothing is shared and nothing needs to be atomic.
// Counters shared between requests live in APCu or Redis (apcu_inc, INCR), which are
// atomic on their side. The same counting, one handler after another:
$requests = 0;
$slowest = 0;
for ($w = 0; $w < 4; $w++) {
    for ($i = 0; $i < 1000; $i++) {
        $ms = ($i * 7 + $w * 13) % 997; // made-up latencies, 0 to 996ms
        $requests++;
        $slowest = max($slowest, $ms);
    }
}
echo "requests: $requests\n";
echo "slowest: $slowest ms\n";
