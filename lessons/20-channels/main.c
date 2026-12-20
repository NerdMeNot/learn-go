#include <pthread.h>
#include <stdio.h>
#include <string.h>
#include <unistd.h>

/* A pipe is the nearest thing in C: the writer closes its end, and the reader
   then gets end-of-file. Each word is written with its newline. */
static void *produce(void *arg) {
    int fd = *(int *)arg;
    const char *words[] = {"share", "memory", "by", "communicating"};
    for (int i = 0; i < 4; i++) {
        dprintf(fd, "%s\n", words[i]);
    }
    close(fd);
    return NULL;
}

int main(void) {
    int fds[2];
    if (pipe(fds) != 0) return 1;
    pthread_t t;
    pthread_create(&t, NULL, produce, &fds[1]);

    FILE *in = fdopen(fds[0], "r");
    char line[64];
    while (fgets(line, sizeof line, in)) {
        line[strcspn(line, "\n")] = '\0';
        printf("got: %s\n", line);
    }
    printf("after close: fgets returns NULL, feof=%d\n", feof(in));
    pthread_join(t, NULL);
    fclose(in);
    return 0;
}
