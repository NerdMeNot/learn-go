#include <malloc.h>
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

static const char *size(long mb) { return mb < 50 ? "under 50 MB" : "150 MB or more"; }

int main(void) {
    enum { N = 200000 };
    static char *cache[N];
    for (int i = 0; i < N; i++) {
        cache[i] = malloc(1024);
        memset(cache[i], i, 1024); // a 200 MB spike
    }
    printf("during the spike, RSS: %s\n", size(rss_mb()));
    for (int i = N - 1; i >= 0; i--) free(cache[i]);
    printf("after free, RSS: %s\n", size(rss_mb()));
    malloc_trim(0); // glibc: give free memory back to the kernel now
    printf("after malloc_trim, RSS: %s\n", size(rss_mb()));
    return 0;
}
