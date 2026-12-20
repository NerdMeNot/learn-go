#include <stdio.h>
#include <string.h>
#include <time.h>

// C has no benchmark runner; clock_gettime around a loop stands in. (Google Benchmark is
// the usual library for C and C++.)
static char text[4500];

// Splitting means copying, as strtok needs a writable buffer.
static int count_fields(const char *s) {
    static char buf[sizeof text];
    strcpy(buf, s);
    int n = 0;
    for (char *w = strtok(buf, " \n\t"); w; w = strtok(NULL, " \n\t")) n++;
    return n;
}

static int count_words(const char *s) {
    int n = 0, in_word = 0;
    for (; *s; s++) {
        int space = *s == ' ' || *s == '\n' || *s == '\t';
        if (!space && !in_word) n++;
        in_word = !space;
    }
    return n;
}

static double ns_now(void) {
    struct timespec t;
    clock_gettime(CLOCK_MONOTONIC, &t);
    return t.tv_sec * 1e9 + t.tv_nsec;
}

int main(void) {
    for (int i = 0; i < 100; i++) strcat(text, "the quick brown fox jumps over the lazy dog\n");
    const char *names[] = {"count_fields", "count_words"};
    int (*fs[])(const char *) = {count_fields, count_words};
    for (int f = 0; f < 2; f++) {
        int runs = 20000;
        long sink = 0;
        double start = ns_now();
        for (int i = 0; i < runs; i++) sink += fs[f](text);
        printf("%s: %.0f ns per call (%d runs, sink %ld)\n", names[f], (ns_now() - start) / runs, runs, sink);
    }
    return 0;
}
