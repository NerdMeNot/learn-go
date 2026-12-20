<?php
final class Cart
{
    public int $items = 0;
    public int $total = 0;

    public function add(int $price): void
    {
        $this->items++;
        $this->total += $price;
    }
}

$cart = new Cart();
$cart->add(12);
$cart->add(3);
echo "items: {$cart->items} total: {$cart->total}\n";
