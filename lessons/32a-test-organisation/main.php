<?php
// PHP has no test runner built in (PHPUnit is the usual one); plain checks stand in here.
function loadConfig(string $path): array {
    $lines = @file($path, FILE_IGNORE_NEW_LINES);
    if ($lines === false) throw new RuntimeException("$path: cannot open");
    $cfg = [];
    foreach ($lines as $raw) {
        $line = trim($raw);
        if ($line === '' || str_starts_with($line, '#')) continue;
        [$k, $v] = array_pad(explode('=', $line, 2), 2, null);
        if ($v === null) throw new RuntimeException("$path: no = in $line");
        $cfg[trim($k)] = trim($v);
    }
    return $cfg;
}

$dir = sys_get_temp_dir() . '/app-' . getmypid();
mkdir($dir);
try {
    file_put_contents("$dir/app.conf", "# shop settings\nport = 8080\nname = shop\n");
    assert(loadConfig("$dir/app.conf") === ['port' => '8080', 'name' => 'shop']);
    echo "ok: loads a config", PHP_EOL;
    try { loadConfig("$dir/missing.conf"); echo "FAIL: no error", PHP_EOL; }
    catch (RuntimeException $e) { echo "ok: missing file", PHP_EOL; }
} finally {
    unlink("$dir/app.conf");
    rmdir($dir); // the teardown is yours to write
}
