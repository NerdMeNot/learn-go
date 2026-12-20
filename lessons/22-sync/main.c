#include <pthread.h>
#include <stdio.h>

// Two fixed pages instead of a map: C has no map type (see the Maps lesson).
struct visits {
    pthread_mutex_t mu; // guards home and about
    int home, about;
};

static struct visits visits = {PTHREAD_MUTEX_INITIALIZER, 0, 0};

static void record(int *page) {
    pthread_mutex_lock(&visits.mu);
    (*page)++;
    pthread_mutex_unlock(&visits.mu); // every return path must unlock: no defer in C
}

static void *worker(void *arg) {
    (void)arg;
    for (int i = 0; i < 1000; i++) {
        record(&visits.home);
        if (i % 2 == 0) record(&visits.about);
    }
    return NULL;
}

int main(void) {
    pthread_t t[4];
    for (int i = 0; i < 4; i++) pthread_create(&t[i], NULL, worker, NULL);
    for (int i = 0; i < 4; i++) pthread_join(t[i], NULL);
    printf("/home: %d\n/about: %d\n", visits.home, visits.about);
    return 0;
}
