<?php
$utc = new DateTimeZone('UTC');
$start = new DateTimeImmutable('2026-11-28 15:30:00', $utc);
$timeout = new DateInterval('PT90S');
echo "timeout: ", $timeout->format('%ss'), PHP_EOL;

$end = $start->add($timeout);
echo "end: ", $end->format('Y-m-d H:i:s'), PHP_EOL;
echo "RFC 3339: ", $end->format(DATE_RFC3339), PHP_EOL;

$xmas = DateTimeImmutable::createFromFormat('!Y-m-d', '2026-12-25', $utc);
echo "until Christmas: ", $start->diff($xmas)->format('%a days %h:%I'), PHP_EOL;
echo "before? ", var_export($start < $xmas, true), PHP_EOL;
