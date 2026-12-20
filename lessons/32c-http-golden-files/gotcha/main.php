<?php
// PHP's CLI has no server to send headers to, but it tracks them the same way.
echo '{"greeting":"hello"}', "\n";
header("Content-Type: application/json"); // after the body
var_dump(headers_sent());
