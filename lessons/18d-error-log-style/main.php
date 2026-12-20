<?php
// error_log and printf are the built-in tools; structured logging (PSR-3,
// Monolog) comes from packages.
function logLine(string $level, string $msg, array $attrs): void
{
    $pairs = [];
    foreach ($attrs as $k => $v) {
        $pairs[] = is_string($v) ? sprintf('%s="%s"', $k, $v) : "$k=$v";
    }
    echo "level=$level msg=\"$msg\" " . implode(' ', $pairs) . "\n";
}

final class NotFound extends RuntimeException
{
}

function loadConfig(string $path): string
{
    if (!file_exists($path)) {
        throw new NotFound("load config: open $path: no such file");
    }
    return file_get_contents($path);
}

try {
    $data = loadConfig("app.json");
} catch (NotFound $e) {
    logLine("WARN", "using default config", ["err" => $e->getMessage()]);
    $data = "{}";
}
logLine("INFO", "started", ["config_bytes" => strlen($data), "port" => 8080]);
