#include <stdio.h>
#include <stdlib.h>
#include <string.h>

// C has no interning: the table is yours, and so is freeing what you copied.
#define N 1000000

static const char *pool[8];
static int pooled;

static const char *intern(const char *s) {
    for (int i = 0; i < pooled; i++)
        if (strcmp(pool[i], s) == 0) return pool[i];
    return pool[pooled++] = strdup(s);
}

int main(void) {
    const char *countries[] = {"Germany", "Netherlands", "United Kingdom"};
    const char **interned = malloc(N * sizeof *interned);
    for (int i = 0; i < N; i++) {
        char *fresh = strdup(countries[i % 3]); // a fresh copy, as reading a file would
        interned[i] = intern(fresh);
        free(fresh);
    }
    printf("copies kept in the pool: %d\n", pooled);
    printf("same country, same pointer: %s\n", interned[0] == interned[3] ? "true" : "false");
    free(interned);
    for (int i = 0; i < pooled; i++) free((void *)pool[i]);
    return 0;
}
