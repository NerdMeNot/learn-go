#include <stdio.h>
#include <stdlib.h>

// The hand-made growable array every C programmer writes: pointer, length,
// capacity. append grows the buffer only when it is full, exactly as Go does.
typedef struct { const char **data; size_t len, cap; } slice;

static slice append(slice s, const char *x) {
    if (s.len == s.cap) {
        s.cap = s.cap ? 2 * s.cap : 2;
        const char **bigger = malloc(s.cap * sizeof *bigger);
        for (size_t i = 0; i < s.len; i++) bigger[i] = s.data[i];
        s.data = bigger; // (the old buffer is leaked, to keep this short)
    }
    s.data[s.len++] = x;
    return s;
}

static void print(const char *label, slice s) {
    printf("%s [", label);
    for (size_t i = 0; i < s.len; i++) printf(i ? " %s" : "%s", s.data[i]);
    printf("]\n");
}

int main(void) {
    slice path = {0};
    path = append(path, "home");
    path = append(path, "ana");
    path = append(path, "docs");

    slice photos = append(path, "photos");
    slice music = append(path, "music");

    print("photos:", photos);
    print("music:", music);
    return 0;
}
