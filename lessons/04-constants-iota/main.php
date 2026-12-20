<?php
const GREETING = "hello";
const MAX_RETRIES = 3;

enum Weekday: int {
    case Sunday = 0;
    case Monday = 1;
    case Tuesday = 2;
}

const KB = 1 << 10;
const MB = 1 << 20;
const GB = 1 << 30;

echo GREETING, " - retries: ", MAX_RETRIES, "\n";
echo "Sunday: ", Weekday::Sunday->value, " Tuesday: ", Weekday::Tuesday->value, "\n";
echo "KB: ", KB, " MB: ", MB, " GB: ", GB, "\n";
