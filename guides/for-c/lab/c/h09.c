#include <limits.h>
#include <stdio.h>

int main(int argc, char **argv) {
    (void)argv;
    int one = argc;      /* 1: no arguments are passed */
    int zero = argc - 1; /* 0 */

    int big = INT_MAX;
    printf("INT_MAX + 1 = %d\n", big + one); /* signed overflow: undefined */
    printf("10 / 0 = %d\n", 10 / zero);      /* division by zero: undefined */
    return 0;
}
