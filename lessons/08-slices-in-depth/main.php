<?php
$queue = [];
array_push($queue, "a", "b", "c");
echo "queue: " . json_encode($queue) . " len: " . count($queue) . "\n";

$next = array_shift($queue); // drop the first element
echo "next: $next rest: " . json_encode($queue) . "\n";

$more = ["d", "e"];
$queue = [...$queue, ...$more];
echo "queue: " . json_encode($queue) . "\n";

$backup = $queue; // PHP arrays copy on assignment
$queue[0] = "B";
echo "queue: " . json_encode($queue) . " backup: " . json_encode($backup) . "\n";

array_splice($queue, 1, 1);
echo "after delete: " . json_encode($queue) . "\n";
