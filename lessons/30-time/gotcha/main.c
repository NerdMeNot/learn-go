#include <stdio.h>
#include <time.h>

static void print_stamp(const char *label, struct tm t) {
    char buf[32];
    strftime(buf, sizeof buf, "%Y-%m-%d %H:%M:%S", &t); // %H: 24-hour; %I would be 12-hour
    printf("%s %s\n", label, buf);
}

int main(void) {
    struct tm opened = {.tm_year = 2026 - 1900, .tm_mon = 10, .tm_mday = 28, .tm_hour = 9, .tm_min = 15};
    struct tm closed = {.tm_year = 2026 - 1900, .tm_mon = 10, .tm_mday = 28, .tm_hour = 15, .tm_min = 30};
    print_stamp("opened:", opened);
    print_stamp("closed:", closed);
    return 0;
}
