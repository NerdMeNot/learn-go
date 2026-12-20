<?php
function stamp(DateTimeImmutable $t): string {
    return $t->format('Y-m-d h:i:s'); // h is the 12-hour clock; H is the 24-hour one
}

$utc = new DateTimeZone('UTC');
$opened = new DateTimeImmutable('2026-11-28 09:15:00', $utc);
$closed = new DateTimeImmutable('2026-11-28 15:30:00', $utc);
echo "opened: ", stamp($opened), PHP_EOL;
echo "closed: ", stamp($closed), PHP_EOL;
