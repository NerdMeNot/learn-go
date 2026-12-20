<?php

class Inventory
{
    public array $counts; // declared, never made
}

$inv = new Inventory();
echo "apples: ", $inv->counts["apple"] ?? 0, "\n";
$inv->counts["apple"] = 3;
echo "apples: ", $inv->counts["apple"], "\n";
