<?php
function rss_mb(): int
{
    $f = explode(' ', file_get_contents('/proc/self/statm'));
    return intdiv((int) $f[1] * 4096, 1 << 20);
}

function size(int $mb): string { return $mb < 50 ? 'under 50 MB' : '150 MB or more'; }

ini_set('memory_limit', '1G');
$cache = [];
for ($i = 0; $i < 200_000; $i++) {
    $cache[] = str_repeat(chr($i % 256), 1024); // a 200 MB spike of 1 KB strings
}
echo "during the spike, RSS: ", size(rss_mb()), "\n";
$cache = null; // reference count zero: freed at once
gc_collect_cycles();
echo "after dropping it, RSS: ", size(rss_mb()), "\n";
