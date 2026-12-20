#include <stdio.h>
#include <time.h>

// C has no cancellation in its standard library: the deadline is passed in and checked.
static double now(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return ts.tv_sec + ts.tv_nsec / 1e9;
}

// fetch returns 0 when done, -1 when the deadline passed first.
static int fetch(double deadline, double took) {
    double end = now() + took;
    struct timespec step = {0, 5000000};
    while (now() < end) {
        if (now() >= deadline) return -1;
        nanosleep(&step, NULL);
    }
    return 0;
}

int main(void) {
    double deadline = now() + 0.1;
    const char *names[] = {"fast", "slow"};
    double took[] = {0.01, 0.5};
    for (int i = 0; i < 2; i++) {
        if (fetch(deadline, took[i]) == 0) printf("%s: done\n", names[i]);
        else printf("%s: deadline exceeded\n", names[i]);
    }
    return 0;
}
