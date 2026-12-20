#include <pthread.h>
#include <stdio.h>

// A bounded queue of two items: put waits while it is full, get waits while it is empty.
#define LIMIT 2
static int items[LIMIT], head, count;
static pthread_mutex_t mu = PTHREAD_MUTEX_INITIALIZER;
static pthread_cond_t not_full = PTHREAD_COND_INITIALIZER;
static pthread_cond_t not_empty = PTHREAD_COND_INITIALIZER;

static void put(int item) {
    pthread_mutex_lock(&mu);
    while (count == LIMIT) pthread_cond_wait(&not_full, &mu); // a loop: wake-ups can be spurious
    items[(head + count) % LIMIT] = item;
    count++;
    pthread_cond_signal(&not_empty);
    pthread_mutex_unlock(&mu);
}

static int get(void) {
    pthread_mutex_lock(&mu);
    while (count == 0) pthread_cond_wait(&not_empty, &mu);
    int item = items[head];
    head = (head + 1) % LIMIT;
    count--;
    pthread_cond_signal(&not_full);
    pthread_mutex_unlock(&mu);
    return item;
}

static long sums[2];

static void *producer(void *arg) {
    long p = (long)arg;
    for (int i = 0; i < 50; i++) put(p * 100 + i);
    return NULL;
}

static void *consumer(void *arg) {
    long c = (long)arg;
    for (int i = 0; i < 50; i++) sums[c] += get();
    return NULL;
}

int main(void) {
    pthread_t t[4];
    for (long i = 0; i < 2; i++) pthread_create(&t[i], NULL, producer, (void *)i);
    for (long i = 0; i < 2; i++) pthread_create(&t[2 + i], NULL, consumer, (void *)i);
    for (int i = 0; i < 4; i++) pthread_join(t[i], NULL);
    printf("total of the 100 items: %ld\nleft in the queue: %d\n", sums[0] + sums[1], count);
    return 0;
}
