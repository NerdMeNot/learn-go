#include <pthread.h>
#include <stdatomic.h>
#include <stdio.h>

static long limit = 100;
static atomic_long used, admitted;
static atomic_int ready;

static int allow(void) {
    if (atomic_load(&used) < limit) {
        atomic_fetch_add(&used, 1);
        return 1;
    }
    return 0;
}

static void *handler(void *arg) {
    (void)arg;
    atomic_fetch_add(&ready, 1); // the four handlers start together
    while (atomic_load(&ready) < 4) {
    }
    for (int i = 0; i < 100; i++)
        if (allow()) atomic_fetch_add(&admitted, 1);
    return NULL;
}

int main(void) {
    int over = 0;
    for (int round = 0; round < 1000; round++) {
        atomic_store(&used, 0);
        atomic_store(&admitted, 0);
        atomic_store(&ready, 0);
        pthread_t t[4];
        for (int i = 0; i < 4; i++) pthread_create(&t[i], NULL, handler, NULL);
        for (int i = 0; i < 4; i++) pthread_join(t[i], NULL);
        if (atomic_load(&admitted) > 100) over++;
    }
    printf("rounds that let in more than 100 requests: %d of 1000\n", over);
    return 0;
}
