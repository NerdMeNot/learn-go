<?php
$qty = "10"; // from a form field, say
var_dump($qty + 5); // the numeric string becomes a number

if ($qty) {
    echo "has a quantity\n";
}
if (!"0") {
    echo "\"0\" is false\n";
}
