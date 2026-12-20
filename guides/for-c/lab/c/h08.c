#include <stdio.h>

/* An array parameter is really a pointer: this changes the caller's array. */
static void zero_first(int a[3]) {
    a[0] = 0;
}

int main(void) {
    int a[3] = {1, 2, 3};
    zero_first(a);
    printf("a = %d %d %d\n", a[0], a[1], a[2]);
    return 0;
}
