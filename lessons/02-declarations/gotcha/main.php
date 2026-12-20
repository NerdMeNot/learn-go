<?php
function atoi(string $s): array {
    if (!is_numeric($s)) {
        return [0, "not a number: \"$s\""];
    }
    return [(int)$s, null];
}

function sum(array $fields): array {
    $total = 0;
    $err = null;
    foreach ($fields as $f) {
        [$n, $err] = atoi($f); // the function's $err: a loop is not a new scope
        if ($err !== null) {
            break;
        }
        $total += $n;
    }
    return [$total, $err];
}

[$total, $err] = sum(["10", "20", "x", "5"]);
echo "total: $total\n";
echo "err: " . var_export($err, true) . "\n";
