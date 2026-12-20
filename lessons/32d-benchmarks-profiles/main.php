<?php
// PHP has no benchmark runner built in; hrtime() around a loop stands in (PHPBench is
// the usual library).
$text = str_repeat("the quick brown fox jumps over the lazy dog\n", 100);

function count_fields(string $s): int {
    return count(preg_split('/\s+/', $s, -1, PREG_SPLIT_NO_EMPTY));
}

function count_words(string $s): int {
    $n = 0;
    $inWord = false;
    for ($i = 0, $len = strlen($s); $i < $len; $i++) {
        $space = $s[$i] === ' ' || $s[$i] === "\n" || $s[$i] === "\t";
        if (!$space && !$inWord) $n++;
        $inWord = !$space;
    }
    return $n;
}

$runs = 5000;
foreach (['count_fields', 'count_words'] as $f) {
    $start = hrtime(true);
    for ($i = 0; $i < $runs; $i++) $f($text);
    printf("%s: %d ns per call (%d runs)\n", $f, (hrtime(true) - $start) / $runs, $runs);
}
