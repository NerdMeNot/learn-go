#include <pthread.h>
#include <stdio.h>

static long count = 0;

static void *work(void *arg) {
    (void)arg;
    for (int i = 0; i < 1000000; i++) {
        count++; /* read, add, write: not atomic */
    }
    return NULL;
}

int main(void) {
    pthread_t a, b;
    pthread_create(&a, NULL, work, NULL);
    pthread_create(&b, NULL, work, NULL);
    pthread_join(a, NULL);
    pthread_join(b, NULL);
    printf("count = %ld (expected 2000000)\n", count);
    return 0;
}
