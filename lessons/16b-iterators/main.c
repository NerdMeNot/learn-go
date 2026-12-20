#include <stdbool.h>
#include <stdio.h>

/* No iterators in C: the usual shape is a callback that returns false to stop,
   which is exactly what a Go iterator is. */
static void fib(bool (*yield)(int, void *), void *ctx) {
    int a = 0, b = 1;
    for (;;) {
        if (!yield(a, ctx)) return;
        int next = a + b;
        a = b;
        b = next;
    }
}

struct list { int items[32]; int len; };

static bool keep_small(int n, void *ctx) {
    struct list *l = ctx;
    if (n > 50) return false;
    l->items[l->len++] = n;
    return true;
}

int main(void) {
    struct list small = {.len = 0};
    fib(keep_small, &small);
    printf("under 50: [");
    for (int i = 0; i < small.len; i++) printf(i ? " %d" : "%d", small.items[i]);
    printf("]\n");

    const char *steps[] = {"mix", "bake", "eat"};
    for (int i = 2; i >= 0; i--) printf("undo %d %s\n", i, steps[i]);
    return 0;
}
