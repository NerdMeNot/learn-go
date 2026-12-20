#define _GNU_SOURCE
#include <pthread.h>
#include <sched.h>
#include <stdio.h>

static long counter = 0;

static void *work(void *arg) {
    (void)arg;
    for (int i = 0; i < 1000000; i++) counter++;
    return NULL;
}

int main(void) {
    cpu_set_t one;
    CPU_ZERO(&one);
    CPU_SET(0, &one);
    sched_setaffinity(0, sizeof one, &one); // one CPU: one thread runs at a time
    pthread_t a, b;
    pthread_create(&a, NULL, work, NULL);
    pthread_create(&b, NULL, work, NULL);
    pthread_join(a, NULL);
    pthread_join(b, NULL);
    printf("counter: %ld\n", counter);
    return 0;
}
