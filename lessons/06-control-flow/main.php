<?php
for ($i = 0; $i < 3; $i++) {
    echo $i, " ";
}
echo "\n";

$n = 1;
while ($n < 100) {
    $n *= 3;
}
echo "n: $n\n";

foreach (["go", "is", "fun"] as $i => $word) {
    echo "$i $word\n";
}

if (($size = strlen("gopher")) > 5) {
    echo "long word: $size\n";
}

foreach (["sat", "mon"] as $day) {
    switch ($day) {
        case "sat":
        case "sun":
            echo "$day weekend\n";
            break;
        default:
            echo "$day weekday\n";
    }
}
