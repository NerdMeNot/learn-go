<?php
function process(array $items): void {
    $count = 0;
    try {
        foreach ($items as $item) {
            echo "item: $item\n";
            $count++;
        }
    } finally {
        echo "processed $count items\n";
    }
}

process(["a", "b", "c"]);
