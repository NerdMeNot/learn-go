<?php
// PHP has no generics; array_filter, array_map and array_reduce work on any array.
final class Invoice
{
    public function __construct(
        public string $id,
        public int $amount,
        public bool $paid,
    ) {}

    public function isPaid(): bool
    {
        return $this->paid;
    }
}

$invoices = [
    new Invoice("INV-1", 120, true),
    new Invoice("INV-2", 80, false),
    new Invoice("INV-3", 230, true),
];

$paidOnes = array_filter($invoices, fn(Invoice $i) => $i->isPaid());
$amounts = array_map(fn(Invoice $i) => $i->amount, $paidOnes);
$paid = array_reduce($amounts, fn(int $sum, int $n) => $sum + $n, 0);
echo "paid total: $paid\n";

$ids = array_map(fn(Invoice $i) => $i->id, $invoices);
echo "ids: [" . implode(" ", $ids) . "] (" . gettype($ids) . ")\n";
