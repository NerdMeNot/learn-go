<?php
class Node { public ?Node $other = null; }

$a = new Node();
unset($a); // reference count zero: freed now, no collector involved

// The cycle collector is only for cycles, which reference counting can't free.
$x = new Node();
$y = new Node();
$x->other = $y;
$y->other = $x;
unset($x, $y);
echo "cycles collected by gc_collect_cycles(): ", gc_collect_cycles(), "\n";
echo "collector runs once this many possible roots pile up: ", gc_status()['threshold'], "\n";
