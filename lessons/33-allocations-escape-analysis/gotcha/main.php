<?php
final class Order
{
    public static int $formatted = 0; // how many times an order was turned into text

    public function __construct(public int $id) {}

    public function __toString(): string
    {
        self::$formatted++;
        return "order {$this->id}";
    }
}

const DEBUG = false; // debug logging is off

function debug(string $message): void
{
    if (DEBUG) {
        fwrite(STDERR, $message . "\n");
    }
}

$orders = [];
for ($i = 0; $i < 1000; $i++) {
    $orders[] = new Order(1000 + $i);
}
foreach ($orders as $order) {
    debug("processing {$order}"); // the string is built before debug() runs
}
echo "interpolated string, orders formatted: ", Order::$formatted, "\n";
