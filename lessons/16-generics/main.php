<?php
// PHP has no generics in the language. Tools such as PHPStan and Psalm read
// @template in doc comments; PHP itself ignores them.

/** @template T @param list<T> $xs @return T */
function largest(array $xs): mixed {
    $best = $xs[0];
    foreach (array_slice($xs, 1) as $x) {
        if ($x > $best) $best = $x;
    }
    return $best;
}

/** @template T */
class Stack {
    private array $items = [];
    public function push(mixed $x): void { $this->items[] = $x; }
    public function pop(): mixed { return array_pop($this->items); }
}

echo "largest int: ", largest([3, 9, 4]), "\n";
echo "largest string: ", largest(["pear", "apple", "fig"]), "\n";

$s = new Stack();
$s->push("a");
$s->push("b");
echo "pop: ", $s->pop(), "\n";
$s->pop();
echo "pop on empty: ", var_export($s->pop(), true), "\n";
