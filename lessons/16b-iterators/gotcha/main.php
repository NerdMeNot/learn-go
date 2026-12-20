<?php
class Tree implements IteratorAggregate {
    public function __construct(
        public int $val,
        public ?Tree $left = null,
        public ?Tree $right = null,
    ) {}

    public function getIterator(): Generator {
        if ($this->left) yield from $this->left;
        yield $this->val;
        if ($this->right) yield from $this->right;
    }
}

$tree = new Tree(4, new Tree(2, new Tree(1), new Tree(3)), new Tree(6, new Tree(5), new Tree(7)));
foreach ($tree as $v) {
    if ($v > 2) break;
    echo "v: $v\n";
}
echo "done\n";
