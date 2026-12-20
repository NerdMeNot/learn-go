<?php
class OutOfRange extends RangeException {}

function parsePort(string $s): int {
    $n = (int)$s;
    if ((string)$n !== $s) {
        throw new InvalidArgumentException("parse port \"$s\": not a whole number");
    }
    if ($n < 1 || $n > 65535) {
        throw new OutOfRange("parse port \"$s\": port out of range");
    }
    return $n;
}

foreach (["8080", "eighty", "70000"] as $s) {
    try {
        $port = parsePort($s);
        echo "port: ", $port, "\n";
    } catch (OutOfRange $e) {
        echo "out of range: ", $e->getMessage(), "\n";
    } catch (InvalidArgumentException $e) {
        echo "error: ", $e->getMessage(), "\n";
    }
}
