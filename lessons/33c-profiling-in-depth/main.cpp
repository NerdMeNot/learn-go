#include <chrono>
#include <format>
#include <iostream>

// perf, gprof (with -pg) and Valgrind's callgrind are separate tools, not part of this
// build. A clock around each part of the work is what is left.
static bool is_prime(int n) {
    for (int d = 2; d * d <= n; d++)
        if (n % d == 0) return false;
    return n >= 2;
}

static int count_primes(int limit) {
    int count = 0;
    for (int n = 0; n < limit; n++) count += is_prime(n);
    return count;
}

int main() {
    using clock = std::chrono::steady_clock;
    auto start = clock::now();
    int primes = count_primes(3'000'000);
    std::chrono::duration<double> counting = clock::now() - start;
    start = clock::now();
    std::string text = std::format("primes below 3,000,000: {}", primes);
    std::chrono::duration<double> printing = clock::now() - start;
    std::cout << text << '\n';
    std::cout << "counting took more than 80% of the time: " << std::boolalpha
              << (counting / (counting + printing) > 0.8) << '\n';
}
