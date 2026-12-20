<?php
// PHP has no test runner built in (PHPUnit is the usual one); assert() stands in here.
function slug(string $title): string {
    $words = preg_split('/[^\p{L}\p{N}]+/u', mb_strtolower($title), -1, PREG_SPLIT_NO_EMPTY);
    return implode('-', $words);
}

$cases = [
    ['simple', 'Hello, World!', 'hello-world'],
    ['extra spaces', '  Go   testing  ', 'go-testing'],
    ['accents', 'Café Crème', 'café-crème'],
    ['empty', '', ''],
];
foreach ($cases as [$name, $given, $want]) {
    assert(slug($given) === $want, $name);
    echo "ok: $name", PHP_EOL;
}
