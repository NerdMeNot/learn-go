<?php
// PHP has no fake clock built in (PSR-20's ClockInterface is a convention for passing
// one); the cache takes a clock, and the test passes one it moves by hand.
final class Cache {
    private array $data = [];
    public function __construct(private float $ttl, private \Closure $clock) {}
    public function set(string $key, string $value): void {
        $this->data[$key] = [$value, ($this->clock)() + $this->ttl];
    }
    public function get(string $key): ?string {
        [$value, $expires] = $this->data[$key] ?? [null, 0];
        return ($this->clock)() <= $expires ? $value : null;
    }
}

$now = 1000.0;
$c = new Cache(600, function () use (&$now) { return $now; });
$c->set("session", "ana");
$now += 600;
if ($c->get("session") !== "ana") exit("expired too early\n");
$now += 0.001;
if ($c->get("session") !== null) exit("still there after its ttl\n");
echo "ok: cache expiry\n";
