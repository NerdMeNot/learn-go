#include <pthread.h>
#include <stdio.h>

struct counter {
    pthread_mutex_t mu;
    int n;
};

static struct counter c = {PTHREAD_MUTEX_INITIALIZER, 0};

// Takes the struct by value: a copy of the count, and of the mutex.
static void inc(struct counter k) {
    pthread_mutex_lock(&k.mu);
    k.n++;
    pthread_mutex_unlock(&k.mu);
}

static void *worker(void *arg) {
    (void)arg;
    for (int i = 0; i < 250; i++) inc(c);
    return NULL;
}

int main(void) {
    pthread_t t[4];
    for (int i = 0; i < 4; i++) pthread_create(&t[i], NULL, worker, NULL);
    for (int i = 0; i < 4; i++) pthread_join(t[i], NULL);
    printf("count: %d\n", c.n);
    return 0;
}
