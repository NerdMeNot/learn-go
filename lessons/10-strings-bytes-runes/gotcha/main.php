<?php
function shorten(string $s, int $n): string {
    if (strlen($s) <= $n) return $s;
    return substr($s, 0, $n) . "…";
}

foreach (["Ana Lima", "José Álvarez", "Zoë"] as $name) {
    echo shorten($name, 4) . "\n";
}
