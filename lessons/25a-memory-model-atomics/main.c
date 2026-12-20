#include <pthread.h>
#include <stdatomic.h>
#include <stdio.h>

static atomic_long requests, slowest; // static: start at zero

static void observe(long ms) {
    atomic_fetch_add(&requests, 1);
    long old = atomic_load(&slowest);
    // On failure, compare_exchange writes the current value into old: loop and retry.
    while (ms > old && !atomic_compare_exchange_weak(&slowest, &old, ms)) {
    }
}

static void *handler(void *arg) {
    long w = (long)arg;
    for (long i = 0; i < 1000; i++) observe((i * 7 + w * 13) % 997); // made-up latencies
    return NULL;
}

int main(void) {
    pthread_t t[4];
    for (long w = 0; w < 4; w++) pthread_create(&t[w], NULL, handler, (void *)w);
    for (int w = 0; w < 4; w++) pthread_join(t[w], NULL);
    printf("requests: %ld\nslowest: %ld ms\n", atomic_load(&requests), atomic_load(&slowest));
    return 0;
}
