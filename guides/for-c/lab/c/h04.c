#include <stdio.h>

struct counter {
    int n;
};

/* Returns the address of a local: it dies when the function returns. */
static struct counter *new_counter(int start) {
    struct counter c = {start};
    return &c;
}

int main(void) {
    struct counter *c = new_counter(42);
    printf("made a counter\n");
    fflush(stdout);
    printf("n = %d\n", c->n);
    return 0;
}
