<?php
// PHP's CLI runs no server here; PSR-7 and PSR-15 (libraries) make a handler a function from
// a request to a response. Without them, a handler as a plain function is tested the same way.
function greet(array $query): array {
    $name = $query['name'] ?? '';
    if ($name === '') {
        return [400, ['Content-Type' => 'text/plain'], "name is required\n"];
    }
    return [200, ['Content-Type' => 'application/json'], json_encode(['greeting' => "hello, $name"])];
}

function check(string $name, bool $ok): void {
    echo ($ok ? 'ok' : 'FAIL'), ": $name\n";
}

[$status, $headers, $body] = greet(['name' => 'Ada']);
check('greet status', $status === 200);
check('greet content type', $headers['Content-Type'] === 'application/json');
check('greet body', json_decode($body, true)['greeting'] === 'hello, Ada');

[$status] = greet([]);
check('no name', $status === 400);
