<?php
// Parse a number from input, and report the failure.
foreach (["42", "forty-two"] as $s) {
    if (!ctype_digit($s)) {
        echo "\"$s\": failed: not an integer\n";
        continue;
    }
    $n = (int) $s;
    echo "\"$s\": got $n\n";
}

// intval never fails: it gives 0 instead.
var_dump(intval("forty-two"));

// json_decode throws only when you ask it to.
try {
    json_decode("{port: 8080}", flags: JSON_THROW_ON_ERROR);
} catch (JsonException $e) {
    echo "json_decode threw: ", $e->getMessage(), "\n";
}
