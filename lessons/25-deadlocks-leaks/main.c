#include <pthread.h>
#include <stdio.h>
#include <stdlib.h>

static int squares[5];

static void *worker(void *arg) {
    int id = *(int *)arg; // worker id takes jobs id, id+3, ...
    for (int i = id; i < 5; i += 3) squares[i] = (i + 1) * (i + 1);
    return NULL;
}

int main(void) {
    pthread_t threads[3];
    int ids[3] = {0, 1, 2};
    for (int t = 0; t < 3; t++) pthread_create(&threads[t], NULL, worker, &ids[t]);
    for (int t = 0; t < 3; t++) pthread_join(threads[t], NULL); // wait for each one
    printf("squares: [");
    for (int i = 0; i < 5; i++) printf(i ? " %d" : "%d", squares[i]);
    printf("]\n");
    return 0;
}
