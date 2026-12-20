<?php
class Server
{
    // Constructor promotion: the parameters are the fields. A default for the timeout.
    public function __construct(
        public readonly string $addr,
        public readonly int $timeout = 30,
    ) {
        if ($addr === "") {
            throw new InvalidArgumentException("server: empty address");
        }
    }
}

$s = new Server("localhost:8080");
echo "server: {$s->addr} {$s->timeout}s\n";

try {
    new Server("", timeout: 5); // a named argument (PHP 8)
} catch (InvalidArgumentException $e) {
    echo "error: ", $e->getMessage(), "\n";
}

$b = ""; // strings need no constructor
$b .= "made by a literal, ";
$b .= "ready";
echo $b, "\n";
