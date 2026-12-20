<?php
function run(): int {
    echo "tests ran", PHP_EOL;
    return 0;
}

echo "setup", PHP_EOL;
try {
    exit(run());
} finally {
    echo "teardown", PHP_EOL;
}
