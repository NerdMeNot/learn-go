#include <pthread.h>
#include <stdbool.h>
#include <stdio.h>
#include <string.h>
#include <time.h>

typedef struct {
    const char *text;
    int count;
} job;

/* Stands in for slow work, such as fetching a page. */
static void *word_count(void *arg) {
    job *j = arg;
    struct timespec pause = {0, 50 * 1000 * 1000};
    nanosleep(&pause, NULL);
    int n = 0;
    bool in_word = false;
    for (const char *p = j->text; *p; p++) {
        if (*p == ' ') {
            in_word = false;
        } else if (!in_word) {
            in_word = true;
            n++;
        }
    }
    j->count = n;
    return NULL;
}

int main(void) {
    job jobs[] = {{"go is fun", 0}, {"goroutines are cheap", 0}, {"a channel connects goroutines", 0}};
    pthread_t threads[3];
    for (int i = 0; i < 3; i++) {
        pthread_create(&threads[i], NULL, word_count, &jobs[i]);
    }
    for (int i = 0; i < 3; i++) {
        pthread_join(threads[i], NULL); /* wait for each thread */
    }
    for (int i = 0; i < 3; i++) {
        printf("page %d: %d words\n", i, jobs[i].count);
    }
    return 0;
}
