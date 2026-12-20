<?php
function reset_first(array $xs): void
{
    $xs[0] = 0; // the function has its own copy
}

$a = [1, 2, 3];
$b = $a; // an array is a value: this copies it
$b[0] = 99;
echo json_encode($a), " ", json_encode($b), "\n";

reset_first($a);
echo json_encode($a), "\n";
