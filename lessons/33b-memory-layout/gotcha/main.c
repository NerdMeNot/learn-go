#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

static long rss_mb(void) {
    long size, resident;
    FILE *f = fopen("/proc/self/statm", "r");
    if (fscanf(f, "%ld %ld", &size, &resident) != 2) resident = 0;
    fclose(f);
    return resident * sysconf(_SC_PAGESIZE) >> 20;
}

static char *load(int i) { // a 1 MiB file, read whole
    char *data = malloc(1 << 20);
    memset(data, i, 1 << 20);
    return data;
}

int main(void) {
    char *headers[100];
    for (int i = 0; i < 100; i++) headers[i] = load(i); // header = first 64 bytes of the block
    // free(block) here would leave headers[i] dangling, so all 100 blocks must stay.
    printf("pointing into the blocks, RSS 100 MB or more: %s\n", rss_mb() >= 100 ? "yes" : "no");

    for (int i = 0; i < 100; i++) {
        char *copy = malloc(64);
        memcpy(copy, headers[i], 64); // copy the 64 bytes out...
        free(headers[i]);             // ...then the block can go
        headers[i] = copy;
    }
    printf("after copying out and freeing, RSS under 10 MB: %s\n", rss_mb() < 10 ? "yes" : "no");
    for (int i = 0; i < 100; i++) free(headers[i]);
    return 0;
}
