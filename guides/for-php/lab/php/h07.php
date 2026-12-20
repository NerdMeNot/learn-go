<?php
function connect(string $host, int $port = 5432, float $timeout = 10.0): string
{
    return "$host:$port timeout=$timeout";
}

echo connect('db'), "\n";
echo connect('db', timeout: 2.5), "\n";
