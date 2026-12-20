<?php
// Nominal: a class fits only if it says `implements LineWriter`.
interface LineWriter
{
    public function writeString(string $s): void;
}

function report(LineWriter $w, array $items): void
{
    foreach ($items as $i => $item) {
        $w->writeString(($i + 1) . ". $item\n");
    }
}

$items = ["plug", "socket"];

// Built-in streams cannot implement it, so each gets an adapter class.
report(new class implements LineWriter {
    public function writeString(string $s): void { fwrite(STDOUT, $s); }
}, $items);

$sb = new class implements LineWriter {
    public string $text = "";
    public function writeString(string $s): void { $this->text .= $s; }
};
report($sb, $items);
echo "the adapter holds ", json_encode($sb->text), "\n";
