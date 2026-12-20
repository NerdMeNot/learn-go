#include <stdio.h>

struct Point {
    int x, y;
};

int main(void) {
    struct Point p = {.x = 1, .y = 2};
    struct Point q = p; /* q is a copy of every field */
    q.x = 10;

    printf("p: {%d %d}\n", p.x, p.y);
    printf("q: {%d %d}\n", q.x, q.y);
    /* C has no == for structs: compare the fields */
    printf("p == {1, 2}: %d\n", p.x == 1 && p.y == 2);
    return 0;
}
