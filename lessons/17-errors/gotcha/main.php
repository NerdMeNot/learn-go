<?php
class ConfigNotFound extends RuntimeException {}

function loadConfig(string $path): string {
    if (!file_exists($path)) {
        throw new ConfigNotFound("load config: $path not found");
    }
    return file_get_contents($path);
}

try {
    $data = loadConfig("app.json");
    echo "config: ", strlen($data), " bytes\n";
} catch (ConfigNotFound $e) {
    echo "no config file, using defaults\n";
}
