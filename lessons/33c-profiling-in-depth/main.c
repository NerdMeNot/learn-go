#include <stdio.h>
#include <time.h>

// gprof needs the program built with -pg, and perf is a Linux tool of its own; neither is
// part of this build. A clock around each part of the work is what is left.
static int is_prime(int n) {
    for (int d = 2; d * d <= n; d++)
        if (n % d == 0) return 0;
    return n >= 2;
}

static int count_primes(int limit) {
    int count = 0;
    for (int n = 0; n < limit; n++) count += is_prime(n);
    return count;
}

static double seconds(void) {
    struct timespec t;
    clock_gettime(CLOCK_MONOTONIC, &t);
    return t.tv_sec + t.tv_nsec / 1e9;
}

int main(void) {
    double start = seconds();
    int primes = count_primes(3000000);
    double counting = seconds() - start;
    start = seconds();
    char text[64];
    snprintf(text, sizeof text, "primes below 3,000,000: %d", primes);
    double printing = seconds() - start;
    puts(text);
    printf("counting took more than 80%% of the time: %s\n", counting / (counting + printing) > 0.8 ? "true" : "false");
    return 0;
}
