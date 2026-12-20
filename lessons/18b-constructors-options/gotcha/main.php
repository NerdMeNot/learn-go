<?php
class Sharder
{
    public function __construct(private int $n)
    {
        if ($n < 1) {
            throw new InvalidArgumentException("sharder: need at least one shard");
        }
    }

    public function shard(int $key): int
    {
        return $key % $this->n;
    }
}

class Cache
{
    public Sharder $sharder; // a typed property, never set
}

$s = new Sharder(4);
echo "shard: ", $s->shard(10), "\n";
$c = new Cache();
echo "shard: ", $c->sharder->shard(10), "\n";
