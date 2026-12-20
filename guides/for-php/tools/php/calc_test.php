<?php
// PHPUnit is not in the image, so this is a plain check that exits 1 on failure.
require __DIR__ . '/calc.php';

if (add(2, 3) !== 5) {
    fwrite(STDERR, "add(2, 3) != 5\n");
    exit(1);
}
echo "ok\n";
