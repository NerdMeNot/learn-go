#include <locale.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <wchar.h>
#include <wctype.h>

int main(void) {
    setlocale(LC_ALL, "C.UTF-8");
    const char *s = "héllo, 世界";
    printf("bytes: %zu\n", strlen(s)); // a C string is bytes too
    printf("characters: %zu\n", mbstowcs(NULL, s, 0));

    wchar_t w[32];
    size_t n = mbstowcs(w, s, 32);
    for (size_t i = 0; i < n; i++) w[i] = towupper(w[i]);
    printf("upper: %ls\n", w);
    printf("has 世界: %s\n", strstr(s, "世界") ? "true" : "false");

    const char *t = "hé世";
    mbstate_t st = {0};
    for (size_t i = 0; t[i];) { // i is a byte offset, as in Go
        wchar_t c;
        size_t len = mbrtowc(&c, t + i, strlen(t + i), &st);
        printf("at %zu: %lc\n", i, (wint_t)c);
        i += len;
    }

    char built[16] = "";
    for (int k = 0; k < 3; k++) snprintf(built + strlen(built), sizeof built - strlen(built), "%d;", k);
    printf("built: %s\n", built);
    return 0;
}
