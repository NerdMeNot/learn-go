#include <stdio.h>
#include <stdlib.h>

static void print(const char *label, const int *a, size_t n) {
    printf("%s[", label);
    for (size_t i = 0; i < n; i++) printf(i ? " %d" : "%d", a[i]);
    printf("]");
}

int main(void) {
    int week[7] = {0}; // a fixed array, as in Go
    week[0] = 3;
    print("week: ", week, 7);
    printf(" len: %zu\n", sizeof week / sizeof week[0]);

    // A growable list is a pointer, a length and a capacity, kept by hand.
    size_t len = 3, cap = 3;
    int *scores = malloc(cap * sizeof *scores);
    scores[0] = 90; scores[1] = 85; scores[2] = 77;
    if (len == cap) scores = realloc(scores, (cap *= 2) * sizeof *scores);
    scores[len++] = 60;
    print("scores: ", scores, len);
    printf(" len: %zu\n", len);
    print("first two: ", scores, 2);
    printf("\nlast: %d\n", scores[len - 1]);

    int total = 0;
    for (size_t i = 0; i < len; i++) total += scores[i];
    printf("total: %d\n", total);
    free(scores);
    return 0;
}
