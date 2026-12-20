#include <stdio.h>

/* A global's initializer must be a constant: there is no code that runs
   before main, so the set-up is a function main calls by hand. */
static int base;
static int total;

static int trace(const char *name, int v) {
    printf("set %s = %d\n", name, v);
    return v;
}

static void init(void) {
    base = trace("base", 21);
    total = trace("total", base * 2);
    printf("init: total is %d\n", total);
}

int main(void) {
    init();
    printf("main: total is %d\n", total);
    return 0;
}
