<?php
file_put_contents("app.log", "start\n" . str_repeat("x", 100_000) . "\nend\n");

$lines = 0;
$f = fopen("app.log", "r");
while (fgets($f) !== false) {
    $lines++;
}
fclose($f);
echo "lines: $lines\n";
