<?php
// PHP has no threads to send from. A generator gives the same shape in one thread:
// values come out one at a time, and foreach ends when the generator returns.
function produce(string $text): Generator
{
    foreach (explode(' ', $text) as $w) {
        yield $w;
    }
}

$words = produce("share memory by communicating");
foreach ($words as $w) {
    echo "got: $w\n";
}
echo "after the end: ", var_export($words->current(), true), ", valid=", var_export($words->valid(), true), "\n";
