<?php
function numbers() {
    try {
        for ($i = 1; $i <= 3; $i++) {
            echo "generator: yielding $i\n";
            yield $i;
        }
    } finally {
        echo "generator: cleanup\n";
    }
}

$g = numbers();
foreach ($g as $n) {
    echo "loop got $n\n";
    if ($n === 2) break;
}
echo "after the loop\n";
echo "second loop over the same generator:\n";
foreach ($g as $n) {
    echo "loop got $n\n";
    if ($n === 1) break;
}
echo "end of program\n";
