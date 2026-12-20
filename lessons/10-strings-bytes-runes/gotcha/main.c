#include <stdio.h>
#include <string.h>

// shorten copies the first n characters of s into out, adding "…" when it cuts.
static void shorten(const char *s, size_t n, char *out) {
    if (strlen(s) <= n) {
        strcpy(out, s);
        return;
    }
    memcpy(out, s, n);
    strcpy(out + n, "…");
}

int main(void) {
    const char *names[] = {"Ana Lima", "José Álvarez", "Zoë"};
    char buf[64];
    for (int i = 0; i < 3; i++) {
        shorten(names[i], 4, buf);
        printf("%s\n", buf);
    }
    return 0;
}
