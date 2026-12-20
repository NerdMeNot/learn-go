<?php
// PHP has no threads in its standard build. The nearest thing to select is
// stream_select, which waits on several streams at once: here, the output of
// two child processes.
function fetch(string $mirror, int $delayMs) {
    $cmd = [PHP_BINARY, '-r', "usleep($delayMs * 1000); echo '$mirror';"];
    $proc = proc_open($cmd, [1 => ['pipe', 'w']], $pipes);
    return [$proc, $pipes[1]];
}

function first(array $streams, float $seconds): ?string {
    $read = $streams;
    $write = $except = null;
    $ready = stream_select($read, $write, $except, 0, (int)($seconds * 1e6));
    return $ready ? stream_get_contents(array_values($read)[0]) : null;
}

[$pa, $a] = fetch('mirror-a', 300);
[$pb, $b] = fetch('mirror-b', 30);
$m = first([$a, $b], 0.15);
echo $m !== null ? "first answer: $m\n" : "no answer in 150ms\n";

[$pc, $c] = fetch('mirror-c', 500);
$m = first([$c], 0.15);
echo $m !== null ? "answer: $m\n" : "mirror-c: no answer in 150ms\n";
