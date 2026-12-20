<?php
function words(string $s): array {
    return array_map('strtolower', preg_split('/\s+/', $s, -1, PREG_SPLIT_NO_EMPTY));
}

foreach ([['Go Test', ['go', 'test']], ['', []]] as [$given, $want]) {
    $got = words($given);
    printf("words(%s) = %s, want %s: same? %s\n", json_encode($given), json_encode($got),
        json_encode($want), var_export($got === $want, true));
}
