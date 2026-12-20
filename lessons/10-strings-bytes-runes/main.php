<?php
$s = "héllo, 世界";
echo "bytes: " . strlen($s) . "\n"; // strlen counts bytes, like Go's len
echo "characters: " . mb_strlen($s) . "\n";
echo "upper: " . mb_strtoupper($s) . "\n";
echo "has 世界: " . (str_contains($s, "世界") ? "true" : "false") . "\n";

$at = 0;
foreach (mb_str_split("hé世") as $c) { // $at counts bytes, as in Go
    echo "at $at: $c\n";
    $at += strlen($c);
}

$built = "";
for ($n = 0; $n < 3; $n++) $built .= "$n;";
echo "built: $built\n";
