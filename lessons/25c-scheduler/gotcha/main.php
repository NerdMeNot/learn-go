<?php
// PHP has no threads in its standard build; Fibers take turns only when one suspends.
$counter = 0;
$work = function () use (&$counter) {
    for ($i = 0; $i < 1_000_000; $i++) {
        $counter++;
        if ($i % 1000 === 0) Fiber::suspend();
    }
};
$fibers = [new Fiber($work), new Fiber($work)];
foreach ($fibers as $f) $f->start();
while (array_filter($fibers, fn($f) => !$f->isTerminated())) {
    foreach ($fibers as $f) if ($f->isSuspended()) $f->resume();
}
echo "counter: $counter\n";
