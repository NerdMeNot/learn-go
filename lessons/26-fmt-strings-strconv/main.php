<?php
class Point
{
    public function __construct(public int $x, public int $y) {}
}

$p = new Point(3, 4);
echo json_encode($p), " ", get_class($p), "\n";
printf("[%5.1f] [%-5s] [%05d] %s\n", 3.14159, "go", 42, var_export("hi", true));

$parts = array_map('trim', explode(",", "ana, 30 ,  Lisbon"));
echo count($parts), " ", implode("|", $parts), "\n";

$age = (int) $parts[1];
echo "age: ", $age + 1, " null\n";

// (int) never fails: "thirty" becomes 0. is_numeric says whether it was a number.
echo "error: ", (int) "thirty", " ", var_export(is_numeric("thirty"), true), "\n";

$b = "";
for ($i = 0; $i < 3; $i++) {
    $b .= "$i;";
}
echo $b, "\n";
