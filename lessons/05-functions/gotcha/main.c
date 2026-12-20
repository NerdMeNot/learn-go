#include <stdio.h>

// C's variadic functions cannot take an array's elements, so the
// function takes a pointer to the caller's array and its length.
static int *scale(int *scores, int n) {
    int top = 0;
    for (int i = 0; i < n; i++) if (scores[i] > top) top = scores[i];
    for (int i = 0; i < n; i++) scores[i] = scores[i] * 100 / top;
    return scores;
}

static void print(const char *label, const int *xs, int n) {
    printf("%s [", label);
    for (int i = 0; i < n; i++) printf(i ? " %d" : "%d", xs[i]);
    printf("]\n");
}

int main(void) {
    int raw[] = {30, 45, 60};
    int *pct = scale(raw, 3);
    print("pct:", pct, 3);
    print("raw:", raw, 3);
    return 0;
}
