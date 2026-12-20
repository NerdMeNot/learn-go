#include <stdio.h>

int main(void) {
    int count = 0; // without "= 0", a local's value is indeterminate
    const char *name = "Ada";
    const char *city = "London";

    int x = 1, y = 2;
    int tmp = x; // no multiple assignment: swap through a temporary
    x = y;
    y = tmp;

    count = count + 1;
    printf("count: %d\n", count);
    printf("name: %s city: %s\n", name, city);
    printf("x: %d y: %d\n", x, y);
    return 0;
}
