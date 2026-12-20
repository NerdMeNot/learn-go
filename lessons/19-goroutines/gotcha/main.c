#include <pthread.h>
#include <stdio.h>
#include <time.h>

static void *save_report(void *arg) {
    struct timespec pause = {0, 50 * 1000 * 1000};
    nanosleep(&pause, NULL); /* stands in for slow work */
    printf("saved report: total %d\n", *(int *)arg);
    return NULL;
}

int main(void) {
    static int total = 3 + 4 + 5;
    pthread_t t;
    pthread_create(&t, NULL, save_report, &total); /* save in the background */
    printf("total: %d\n", total);
    return 0;
}
