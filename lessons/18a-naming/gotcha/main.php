<?php
class Temp
{
    public function __construct(private float $celsius) {}

    // Go's name for this method, in PHP: echo needs __toString.
    public function String(): string
    {
        return sprintf("%.1f°C", $this->celsius);
    }
}

$t = new Temp(21.5);
echo "temperature: ", $t, "\n";
