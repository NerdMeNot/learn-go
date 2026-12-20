#include <stdio.h>
#include <stdlib.h>

typedef struct { int x, y; } Point;

static int mallocs; // C does not count for you: count the calls you write
static void *counted_malloc(size_t n) { mallocs++; return malloc(n); }

static Point new_point(int x, int y) { return (Point){x, y}; }  // by value: on the stack
static Point *alloc_point(int x, int y) {                       // on the heap, by choice
    Point *p = counted_malloc(sizeof *p);
    p->x = x;
    p->y = y;
    return p;
}

int main(void) {
    int n = 7;
    for (int i = 0; i < 1000; i++) {
        Point p = new_point(n, n);
        n = p.x + p.y - n;
    }
    printf("heap allocations per call:\n");
    printf("  value used and dropped: %d\n", mallocs / 1000);

    mallocs = 0;
    Point *kept[1000];
    for (int i = 0; i < 1000; i++) kept[i] = alloc_point(n, n);
    printf("  malloc'd and kept:      %d\n", mallocs / 1000);
    for (int i = 0; i < 1000; i++) free(kept[i]);  // and freed, by you
    return 0;
}
