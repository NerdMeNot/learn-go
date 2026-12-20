#include <ctype.h>
#include <pthread.h>
#include <stdio.h>
#include <string.h>
#include <unistd.h>

static const char *words[] = {"pipelines", "go", "worker", "fan", "out", "in"};
enum { N = 6, LIMIT = 3 };
static char out[N][16];
static int next = 0, running = 0, most = 0;
static pthread_mutex_t mu = PTHREAD_MUTEX_INITIALIZER;

static void *worker(void *arg) {
    (void)arg;
    for (;;) {
        pthread_mutex_lock(&mu);
        int i = next++;
        if (i < N) { running++; if (running > most) most = running; }
        pthread_mutex_unlock(&mu);
        if (i >= N) return NULL;

        usleep(strlen(words[i]) * 10000); // the slow part
        for (size_t j = 0; j <= strlen(words[i]); j++) out[i][j] = toupper(words[i][j]);

        pthread_mutex_lock(&mu);
        running--;
        pthread_mutex_unlock(&mu);
    }
}

int main(void) {
    pthread_t t[LIMIT]; // the limit is the number of threads
    for (int k = 0; k < LIMIT; k++) pthread_create(&t[k], NULL, worker, NULL);
    for (int k = 0; k < LIMIT; k++) pthread_join(t[k], NULL);
    printf("[");
    for (int i = 0; i < N; i++) printf(i ? " %s" : "%s", out[i]);
    printf("]\ncalls at once, at most: %d\n", most);
    return 0;
}
