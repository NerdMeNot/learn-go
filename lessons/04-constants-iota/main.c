#include <stdio.h>

#define GREETING "hello"
#define MAX_RETRIES 3

enum weekday { SUNDAY, MONDAY, TUESDAY }; // numbered from 0, like iota

enum { KB = 1 << 10, MB = 1 << 20, GB = 1 << 30 };

int main(void) {
    printf("%s - retries: %d\n", GREETING, MAX_RETRIES);
    printf("Sunday: %d Tuesday: %d\n", SUNDAY, TUESDAY);
    printf("KB: %d MB: %d GB: %d\n", KB, MB, GB);
    return 0;
}
