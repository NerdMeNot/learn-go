<?php
// PHP has references: &$n makes the parameter another name for the caller's variable.
function double(int &$n): void
{
    $n *= 2;
}

$x = 21;
$p = &$x; // $p is another name for $x
echo "x: $x  p: $p\n";
$p = 22;
echo "x after \$p = 22: $x\n";

double($x);
echo "x after double(\$x): $x\n";

$none = null;
echo "none === null: ", var_export($none === null, true), "\n";
