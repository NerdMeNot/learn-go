<?php
// One thread: the jobs run in turn, and the handler runs between them.
pcntl_async_signals(true);
$stopping = false;
pcntl_signal(SIGTERM, function () use (&$stopping) { $stopping = true; });

$jobs = [1, 2, 3];
exec("kill -TERM " . getmypid()); // what Kubernetes or Ctrl-C would do (no posix extension here)

while (true) {
    $n = array_shift($jobs);
    if ($n === null) {
        if ($stopping) {
            echo "worker: stopping\n";
            break;
        }
        usleep(10000);
        continue;
    }
    usleep(50000); // the job
    echo "worker: finished job $n\n";
}
echo "main: clean exit\n";
