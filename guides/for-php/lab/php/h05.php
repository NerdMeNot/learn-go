<?php
$ages = ['ana' => 31];
var_dump($ages['bob'] ?? null);

class Index
{
    public $words; // null until set
}

$idx = new Index();
$idx->words['go'] = 1; // writing into null makes an array
var_dump($idx->words);
