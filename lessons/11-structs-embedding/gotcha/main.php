<?php
$users = [
    ["name" => "ana", "active" => false],
    ["name" => "bo", "active" => false],
];
foreach ($users as $u) {
    $u["active"] = true;
}
echo json_encode($users), "\n";
