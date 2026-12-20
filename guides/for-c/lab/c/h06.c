#include <errno.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

int main(void) {
    /* atoi has no way to report a failure: "abc" gives 0. */
    int n = atoi("abc");
    printf("atoi(\"abc\") = %d\n", n);

    /* strtol reports through end and errno, if you remember to look. */
    const char *s = "abc";
    char *end;
    errno = 0;
    long v = strtol(s, &end, 10);
    printf("strtol: %ld, digits read: %s\n", v, end == s ? "none" : "some");

    FILE *f = fopen("missing.txt", "r");
    if (f == NULL) {
        printf("fopen: %s (errno == ENOENT: %d)\n", strerror(errno), errno == ENOENT);
        return 1;
    }
    fclose(f);
    return 0;
}
