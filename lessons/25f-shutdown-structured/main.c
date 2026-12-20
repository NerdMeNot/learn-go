#include <pthread.h>
#include <signal.h>
#include <stdio.h>
#include <unistd.h>

static volatile sig_atomic_t stopping = 0; // about all a handler may safely touch
static void on_term(int sig) { (void)sig; stopping = 1; }

static int jobs[] = {1, 2, 3}, next = 0;
static pthread_mutex_t mu = PTHREAD_MUTEX_INITIALIZER;

static void *worker(void *arg) { // finishes the job in hand, then stops
    (void)arg;
    for (;;) {
        pthread_mutex_lock(&mu);
        int i = next < 3 ? next++ : -1;
        pthread_mutex_unlock(&mu);
        if (i < 0) {
            if (stopping) { printf("worker: stopping\n"); return NULL; }
            usleep(10000);
            continue;
        }
        usleep(50000); // the job
        printf("worker: finished job %d\n", jobs[i]);
    }
}

int main(void) {
    struct sigaction sa = {0};
    sa.sa_handler = on_term;
    sigaction(SIGTERM, &sa, NULL);

    pthread_t t;
    pthread_create(&t, NULL, worker, NULL);
    kill(getpid(), SIGTERM); // what Kubernetes or Ctrl-C would do
    pthread_join(t, NULL);
    printf("main: clean exit\n");
    return 0;
}
