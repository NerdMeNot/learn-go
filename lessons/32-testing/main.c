#include <assert.h>
#include <ctype.h>
#include <stdio.h>
#include <string.h>

// C has no test framework in its library; assert() stands in. isalnum() works on single
// bytes, so this version handles ASCII only, and the accented case is left out.
static void slug(const char *title, char *out) {
    int gap = 0;
    size_t n = 0;
    for (const char *p = title; *p; p++) {
        if (!isalnum((unsigned char)*p)) { gap = 1; continue; }
        if (gap && n > 0) out[n++] = '-';
        out[n++] = (char)tolower((unsigned char)*p);
        gap = 0;
    }
    out[n] = '\0';
}

int main(void) {
    const char *cases[][3] = {
        {"simple", "Hello, World!", "hello-world"},
        {"extra spaces", "  Go   testing  ", "go-testing"},
        {"empty", "", ""},
    };
    char got[64];
    for (size_t i = 0; i < sizeof cases / sizeof cases[0]; i++) {
        slug(cases[i][1], got);
        assert(strcmp(got, cases[i][2]) == 0);
        printf("ok: %s\n", cases[i][0]);
    }
    return 0;
}
