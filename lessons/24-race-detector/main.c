#include <pthread.h>
#include <stdio.h>

static pthread_mutex_t mu = PTHREAD_MUTEX_INITIALIZER;
static int total = 0;

static void *work(void *arg) {
    (void)arg;
    for (int i = 0; i < 100000; i++) {
        pthread_mutex_lock(&mu);
        total++;
        pthread_mutex_unlock(&mu);
    }
    return NULL;
}

int main(void) {
    // Four threads each add 1 to one shared total, 100,000 times.
    pthread_t threads[4];
    for (int t = 0; t < 4; t++) pthread_create(&threads[t], NULL, work, NULL);
    for (int t = 0; t < 4; t++) pthread_join(threads[t], NULL);
    printf("total: %d\n", total);
    return 0;
}
