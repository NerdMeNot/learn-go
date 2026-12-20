#include <stdio.h>

void process(const char **items, int n) {
    int count = 0;
    for (int i = 0; i < n; i++) {
        printf("item: %s\n", items[i]);
        count++;
    }
    /* C's cleanup code is written at the end, so it reads count's final value. */
    printf("processed %d items\n", count);
}

int main(void) {
    const char *items[] = {"a", "b", "c"};
    process(items, 3);
    return 0;
}
