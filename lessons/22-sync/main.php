<?php
// Standard PHP has no threads: each request runs alone, so a counter in memory
// needs no lock. Counters shared between requests live in a database, APCu or
// Redis, which do their own locking. The same counting, one worker after another:
class Visits {
    private array $byPage = [];

    public function record(string $page): void {
        $this->byPage[$page] = ($this->byPage[$page] ?? 0) + 1;
    }

    public function count(string $page): int {
        return $this->byPage[$page] ?? 0;
    }
}

$visits = new Visits();
for ($w = 0; $w < 4; $w++) {
    for ($i = 0; $i < 1000; $i++) {
        $visits->record('/home');
        if ($i % 2 === 0) $visits->record('/about');
    }
}
echo "/home: ", $visits->count('/home'), "\n";
echo "/about: ", $visits->count('/about'), "\n";
