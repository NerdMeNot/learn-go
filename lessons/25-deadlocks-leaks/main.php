<?php
// PHP's standard build has no threads: the "workers" run one after another,
// and nothing can be left waiting.
$squares = array_map(fn($n) => $n * $n, range(1, 5));
sort($squares);
echo "squares: [", implode(" ", $squares), "]\n";
