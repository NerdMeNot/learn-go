<?php
function load(int $i): string { return str_repeat(chr($i % 256), 1 << 20); } // a 1 MiB file

function fileHeader(int $i): string { return substr(load($i), 0, 64); } // substr copies

$before = memory_get_usage();
$headers = [];
for ($i = 0; $i < 100; $i++) {
    $headers[] = fileHeader($i);
}
echo "headers kept: ", count($headers), " x ", strlen($headers[0]), " bytes\n";
echo "memory still in use, under 1 MB: ", var_export(memory_get_usage() - $before < (1 << 20), true), "\n";
