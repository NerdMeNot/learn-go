#include <pthread.h>
#include <stdio.h>

static int total = 0;

static void *work(void *arg) {
    (void)arg;
    for (int i = 0; i < 100000; i++) total++;
    return NULL;
}

int main(void) {
    pthread_t a, b;
    pthread_create(&a, NULL, work, NULL);
    pthread_create(&b, NULL, work, NULL);
    pthread_join(a, NULL);
    pthread_join(b, NULL);
    printf("total: %d\n", total);
    return 0;
}
