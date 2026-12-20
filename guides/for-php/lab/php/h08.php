<?php
// The built-in server runs this script from the top for every request.
$hits = [];
$path = parse_url($_SERVER['REQUEST_URI'], PHP_URL_PATH);
$hits[$path] = ($hits[$path] ?? 0) + 1;
echo "$path seen {$hits[$path]} times\n";
