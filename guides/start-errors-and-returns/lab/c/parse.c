/* Parse a number from input, and report the failure. */
#include <errno.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

/* Returns 0 and stores the number in *out, or returns -1 and leaves *out alone. */
static int parse(const char *s, long *out) {
    char *end;
    errno = 0;
    long n = strtol(s, &end, 10);
    if (end == s || *end != '\0') {
        errno = EINVAL;
        return -1;
    }
    if (errno == ERANGE) {
        return -1;
    }
    *out = n;
    return 0;
}

int main(void) {
    const char *inputs[] = {"42", "forty-two", "99999999999999999999"};
    for (int i = 0; i < 3; i++) {
        long n;
        if (parse(inputs[i], &n) != 0) {
            printf("\"%s\": failed: %s\n", inputs[i], strerror(errno));
            continue;
        }
        printf("\"%s\": got %ld\n", inputs[i], n);
    }

    /* atoi has no way to report failure: it gives 0. */
    printf("atoi: %d\n", atoi("forty-two"));
    return 0;
}
