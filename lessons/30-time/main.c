#define _GNU_SOURCE // for timegm and strptime
#include <stdio.h>
#include <time.h>

int main(void) {
    struct tm tm = {.tm_year = 2026 - 1900, .tm_mon = 10, .tm_mday = 28, .tm_hour = 15, .tm_min = 30};
    time_t start = timegm(&tm); // seconds since 1970, read as UTC
    int timeout = 90;           // a plain number of seconds
    printf("timeout: %ds\n", timeout);

    time_t end = start + timeout;
    char buf[64];
    strftime(buf, sizeof buf, "%Y-%m-%d %H:%M:%S", gmtime(&end));
    printf("end: %s\n", buf);
    strftime(buf, sizeof buf, "%Y-%m-%dT%H:%M:%SZ", gmtime(&end));
    printf("RFC 3339: %s\n", buf);

    struct tm x = {0};
    strptime("2026-12-25", "%Y-%m-%d", &x);
    time_t xmas = timegm(&x);
    printf("until Christmas: %.0f seconds\n", difftime(xmas, start));
    printf("before? %s\n", start < xmas ? "true" : "false");
    return 0;
}
