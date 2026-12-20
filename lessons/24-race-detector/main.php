<?php
// PHP's standard build has no threads: the four workers run one after another.
// (The parallel extension adds threads, with no shared variables to race on.)
$total = 0;
for ($w = 0; $w < 4; $w++) {
    for ($i = 0; $i < 100_000; $i++) {
        $total++;
    }
}
echo "total: $total\n";
