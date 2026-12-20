#include <stdio.h>
#include <stdlib.h>

// C has no defer; atexit() registers a function that exit() calls.
static void teardown(void) { puts("teardown"); }

static int run(void) {
    puts("tests ran");
    return 0;
}

int main(void) {
    puts("setup");
    atexit(teardown);
    exit(run());
}
