<?php
// PHP has no threads in its standard build. Fibers waiting on timers need a loop that
// resumes each one when its time comes: here, a small one written by hand.
function os_threads(): string {
    foreach (file("/proc/self/status") as $line) {
        if (str_starts_with($line, "Threads:")) return trim(substr($line, 8));
    }
    return "?";
}

$tasks = 1000;
$start = hrtime(true);
$fibers = [];
for ($i = 0; $i < $tasks; $i++) {
    $f = new Fiber(function () {
        Fiber::suspend(hrtime(true) + 1_000_000_000); // wake me in 1s
    });
    $fibers[] = [$f, $f->start()];
}
echo "fibers waiting: $tasks\n";
echo "OS threads: ", os_threads(), "\n";
while ($fibers) {
    foreach ($fibers as $k => [$f, $wake]) {
        if (hrtime(true) >= $wake) { $f->resume(); unset($fibers[$k]); }
    }
    usleep(1000);
}
echo "all done in under 2s: ", var_export((hrtime(true) - $start) < 2_000_000_000, true), "\n";
