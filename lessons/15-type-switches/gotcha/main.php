<?php
$body = '{"name": "Ana", "age": 30}';
$data = json_decode($body, true);

$name = $data["name"];
$age = $data["age"]; // json_decode gives an int for 30
echo $name, " next year: ", $age + 1, "\n";
