<?php
$count = 0; // PHP has no declaration without a value
$name = "Ada";
$city = "London";

[$x, $y] = [1, 2];
[$x, $y] = [$y, $x];

$count = $count + 1;
echo "count: $count\n";
echo "name: $name city: $city\n";
echo "x: $x y: $y\n";
