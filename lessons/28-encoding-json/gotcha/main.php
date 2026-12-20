<?php
$products = [
    ["name" => "mug", "stock" => 0], // sold out
    ["name" => "pen", "stock" => 12],
];
// leave out what we don't know
echo json_encode(array_map(fn($p) => array_filter($p), $products)), "\n";
