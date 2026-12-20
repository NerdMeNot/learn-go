<?php
$timeout = 0;

// "init": set up the configuration before anything else uses it.
$timeout = 5;

final class Client
{
    public function __construct(public int $timeout)
    {
    }
}

// client is made from the configuration.
$client = new Client($timeout);

echo "client timeout: {$client->timeout}s\n";
