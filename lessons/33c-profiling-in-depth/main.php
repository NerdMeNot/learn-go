<?php
// PHP ships no profiler; Xdebug and SPX are extensions you install. A clock around each part
// of the work is what is left.
function isPrime(int $n): bool
{
    for ($d = 2; $d * $d <= $n; $d++) {
        if ($n % $d === 0) {
            return false;
        }
    }
    return $n >= 2;
}

function countPrimes(int $limit): int
{
    $count = 0;
    for ($n = 0; $n < $limit; $n++) {
        if (isPrime($n)) {
            $count++;
        }
    }
    return $count;
}

$start = hrtime(true);
$primes = countPrimes(300_000);
$counting = hrtime(true) - $start;
$start = hrtime(true);
$text = "primes below 300,000: $primes\n";
$printing = hrtime(true) - $start;
echo $text;
echo "counting took more than 80% of the time: ", var_export($counting / ($counting + $printing) > 0.8, true), "\n";
