<?php
// Stands in for slow work, such as fetching a page.
function wordCount(string $text): int
{
    usleep(50_000);
    return count(preg_split('/\s+/', $text));
}

$pages = ["go is fun", "goroutines are cheap", "a channel connects goroutines"];

// Standard PHP has no threads: the three calls run one after another.
$counts = array_map('wordCount', $pages);

foreach ($counts as $i => $n) {
    echo "page $i: $n words\n";
}
