#include <stdio.h>
#include <stdlib.h>

static int frees;

int main(void) {
    for (int i = 0; i < 400000; i++) { // 400 MB, one kilobyte at a time
        char *p = malloc(1024);
        p[0] = 1;
        free(p); // no collector: memory goes back when you say so
        frees++;
    }
    printf("collector: none; frees you wrote: %d\n", frees);
    return 0;
}
