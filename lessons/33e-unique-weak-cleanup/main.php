<?php
// PHP interns string literals at compile time, but has no function to intern a string made
// at run time; an array keyed by the string is the usual table. Strings have no identity
// to compare, so the table's size is what can be shown.
$countries = ["Germany", "Netherlands", "United Kingdom"];
$n = 1_000_000;

$table = [];
$interned = [];
for ($i = 0; $i < $n; $i++) {
    $s = str_repeat($countries[$i % 3], 1); // a fresh string, as reading a file would
    $table[$s] ??= $s;
    $interned[] = $table[$s];
}
echo "entries in the table: ", count($table), "\n";
echo "same country, ===: ", var_export($interned[0] === $interned[3], true), "\n";
