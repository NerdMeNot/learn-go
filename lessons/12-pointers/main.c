#include <stdio.h>

static void double_it(int *n) {
    *n *= 2; /* change the int that n points at */
}

int main(void) {
    int x = 21;
    int *p = &x; /* p holds the address of x */

    printf("x: %d  *p: %d\n", x, *p);
    *p = 22;
    printf("x after *p = 22: %d\n", x);

    double_it(&x);
    printf("x after double_it(&x): %d\n", x);

    int *none = NULL;
    printf("none == NULL: %d\n", none == NULL);
    return 0;
}
