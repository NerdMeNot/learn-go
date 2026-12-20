#include <pthread.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <unistd.h>

#define TASKS 1000

static pthread_barrier_t asleep;

static void *task(void *arg) {
    (void)arg;
    pthread_barrier_wait(&asleep);
    sleep(1); // waiting, not computing
    return NULL;
}

static void print_os_threads(void) {
    char line[256];
    FILE *f = fopen("/proc/self/status", "r");
    while (fgets(line, sizeof line, f))
        if (strncmp(line, "Threads:", 8) == 0) printf("OS threads: %d\n", atoi(line + 8));
    fclose(f);
}

int main(void) {
    struct timespec t0, t1;
    clock_gettime(CLOCK_MONOTONIC, &t0);
    pthread_barrier_init(&asleep, NULL, TASKS + 1);
    static pthread_t threads[TASKS];
    for (int i = 0; i < TASKS; i++) pthread_create(&threads[i], NULL, task, NULL);
    pthread_barrier_wait(&asleep);
    printf("threads asleep: %d\n", TASKS);
    print_os_threads();
    for (int i = 0; i < TASKS; i++) pthread_join(threads[i], NULL);
    clock_gettime(CLOCK_MONOTONIC, &t1);
    double ms = (t1.tv_sec - t0.tv_sec) * 1e3 + (t1.tv_nsec - t0.tv_nsec) / 1e6;
    printf("all done in under 2s: %s\n", ms < 2000 ? "true" : "false");
    return 0;
}
