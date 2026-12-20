<?php
// PHP is usually the handler behind a web server, not the server itself; a script
// that is both server and client forks: the child answers, the parent asks.
$server = stream_socket_server("tcp://127.0.0.1:0");
$port = (int) substr(strrchr(stream_socket_get_name($server, false), ":"), 1);

$paths = ["/hello/ana", "/bye"];
$pid = pcntl_fork();
if ($pid === 0) {
    foreach ($paths as $_) {
        $conn = stream_socket_accept($server);
        $path = explode(" ", fgets($conn))[1];
        while (($line = fgets($conn)) !== false && $line !== "\r\n");
        if (preg_match('#^/hello/([^/]+)$#', $path, $m)) {
            [$status, $body] = ["200 OK", "hello, {$m[1]}\n"];
        } else {
            [$status, $body] = ["404 Not Found", "404 page not found\n"];
        }
        fwrite($conn, "HTTP/1.1 $status\r\nContent-Length: " . strlen($body) . "\r\nConnection: close\r\n\r\n$body");
        fclose($conn);
    }
    exit(0);
}

$ctx = stream_context_create(["http" => ["timeout" => 5, "ignore_errors" => true]]);
foreach ($paths as $path) {
    $body = file_get_contents("http://127.0.0.1:$port$path", false, $ctx);
    $status = explode(" ", http_get_last_response_headers()[0])[1];
    echo "$path -> $status ", json_encode($body), "\n";
}
pcntl_waitpid($pid, $st);
