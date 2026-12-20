<?php
file_put_contents("notes.txt", "buy milk\ncall ana\n\nfix bike\n");

$data = file_get_contents("notes.txt"); // the whole file at once
echo strlen($data), " bytes, ", substr_count($data, "\n"), " lines\n";

$f = fopen("notes.txt", "r"); // or a line at a time
for ($n = 1; ($line = fgets($f)) !== false; $n++) {
    $line = rtrim($line, "\n");
    if ($line !== "") {
        echo "$n: $line\n";
    }
}
fclose($f);

$missing = @file_get_contents("missing.txt"); // without @, PHP prints a warning
echo error_get_last()["message"], "\n";
echo "does not exist? ", var_export($missing === false && !file_exists("missing.txt"), true), "\n";
