<?php
function process(string $name, string $data): ?string {
    echo "open $name\n";
    try {
        echo "lock\n";
        try {
            if (!isset($data[3])) throw new OutOfRangeException("offset 3 out of range");
            echo "fourth byte: ", ord($data[3]), "\n";
        } finally {
            echo "unlock\n";
        }
    } catch (OutOfRangeException $e) {
        return "process $name: caught: " . $e->getMessage();
    } finally {
        echo "close $name\n";
    }
    return null;
}

$r = process("good.gif", "GIF89a");
echo "result: ", var_export($r, true), "\n";
$r = process("bad.gif", "GI");
echo "result: ", var_export($r, true), "\n";
