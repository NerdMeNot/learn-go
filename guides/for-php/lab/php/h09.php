<?php
// With PHP_CLI_SERVER_WORKERS, requests run in separate worker processes,
// and none of them shares a PHP variable with another.
$hits = [];
$path = parse_url($_SERVER['REQUEST_URI'], PHP_URL_PATH);
$hits[$path] = ($hits[$path] ?? 0) + 1;
echo "$path seen {$hits[$path]} times\n";
