<?php

$ages = ["ana" => 30, "bo" => 25];
$ages["cy"] = 41;

echo "ana: ", $ages["ana"], "\n";
echo "zed: ", $ages["zed"] ?? 0, "\n"; // $ages["zed"] alone would warn

echo "zed there? ", var_export(array_key_exists("zed", $ages), true), " ", $ages["zed"] ?? 0, "\n";

unset($ages["bo"]);
echo "len: ", count($ages), "\n";

ksort($ages);
foreach ($ages as $name => $age) {
    echo "$name $age\n";
}
