<?php
class Plan {
    public function __construct(public string $name, public int $days) {}
}

$p = new Plan("monthly", 30);
$ms = $p->days * 24 * 60 * 60 * 1000;
echo "trial length in ms: $ms\n";
