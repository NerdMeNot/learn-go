#include <stdio.h>
#include <stdlib.h>

// atoi_checked stores the number in *n and returns 0, or returns -1 if s is not a number.
int atoi_checked(const char *s, int *n) {
    char *end;
    long v = strtol(s, &end, 10);
    if (end == s || *end != '\0') {
        return -1;
    }
    *n = (int)v;
    return 0;
}

// sum stores the total in *total_out and returns 0, or -1 if a field is not a number.
int sum(const char *fields[], size_t len, int *total_out) {
    int total = 0;
    int err = 0;
    for (size_t i = 0; i < len; i++) {
        int n;
        int err = atoi_checked(fields[i], &n); // a second err inside the loop
        if (err != 0) {
            break;
        }
        total += n;
    }
    *total_out = total;
    return err;
}

int main(void) {
    const char *fields[] = {"10", "20", "x", "5"};
    int total;
    int err = sum(fields, 4, &total);
    printf("total: %d\n", total);
    printf("err: %d\n", err);
    return 0;
}
