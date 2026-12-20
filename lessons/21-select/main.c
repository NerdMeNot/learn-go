#include <pthread.h>
#include <stdio.h>
#include <string.h>
#include <sys/select.h>
#include <unistd.h>

// Threads write their answer into a pipe, and select(2) waits on the pipes'
// read ends, with a timeout: the system call Go's select is named after.
struct job { const char *mirror; int delay_ms; int fd; };

static void *fetch(void *arg) {
    struct job *j = arg;
    usleep(j->delay_ms * 1000);
    write(j->fd, j->mirror, strlen(j->mirror));
    return NULL;
}

static int start(struct job *j, const char *mirror, int delay_ms) {
    int fds[2];
    pipe(fds);
    *j = (struct job){mirror, delay_ms, fds[1]};
    pthread_t t;
    pthread_create(&t, NULL, fetch, j);
    pthread_detach(t);
    return fds[0];
}

// first waits up to ms for one of the n pipes, and copies its answer into buf.
static int first(int *fds, int n, int ms, char *buf, size_t size) {
    fd_set set;
    FD_ZERO(&set);
    int max = 0;
    for (int i = 0; i < n; i++) { FD_SET(fds[i], &set); if (fds[i] > max) max = fds[i]; }
    struct timeval tv = {0, ms * 1000};
    if (select(max + 1, &set, NULL, NULL, &tv) <= 0) return 0;
    for (int i = 0; i < n; i++)
        if (FD_ISSET(fds[i], &set)) { buf[read(fds[i], buf, size - 1)] = 0; return 1; }
    return 0;
}

int main(void) {
    static struct job ja, jb, jc; // static: the threads may outlive main
    char buf[32];
    int ab[2] = {start(&ja, "mirror-a", 300), start(&jb, "mirror-b", 30)};
    if (first(ab, 2, 150, buf, sizeof buf)) printf("first answer: %s\n", buf);
    else printf("no answer in 150ms\n");

    int c[1] = {start(&jc, "mirror-c", 500)};
    if (first(c, 1, 150, buf, sizeof buf)) printf("answer: %s\n", buf);
    else printf("mirror-c: no answer in 150ms\n");
    return 0;
}
