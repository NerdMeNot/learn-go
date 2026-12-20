#include <stdio.h>

// In C a small value is returned by copy, and nothing goes to the heap unless you call
// malloc. `inline` is a hint; GCC decides, and at -O0 (this page's build) it inlines nothing.
struct point {
    int x, y;
};

static inline struct point new_point(int x, int y) {
    struct point p = {x, y};
    return p;
}

__attribute__((noinline)) static struct point new_point_called(int x, int y) {
    struct point p = {x, y};
    return p;
}

int main(void) {
    long sum = 0;
    for (int i = 0; i < 1000; i++) {
        struct point a = new_point(i, 2), b = new_point_called(i, 2);
        sum += a.x + a.y + b.x + b.y;
    }
    printf("sum: %ld (no heap allocations: there is no malloc)\n", sum);
    return 0;
}
