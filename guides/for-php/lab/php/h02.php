<?php
$cfg = json_decode('{"port": 80a}', true); // invalid JSON
var_dump($cfg);
echo "port ", $cfg['port'] ?? 0, "\n";

// Ask for an exception, forget to catch it, and the script stops.
$cfg = json_decode('{"port": 80a}', true, flags: JSON_THROW_ON_ERROR);
echo "not reached\n";
