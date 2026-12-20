#include <stdio.h>
#include <string.h>

int main(void) {
    for (int i = 0; i < 3; i++) {
        printf("%d ", i);
    }
    printf("\n");

    int n = 1;
    while (n < 100) {
        n *= 3;
    }
    printf("n: %d\n", n);

    const char *words[] = {"go", "is", "fun"};
    for (int i = 0; i < 3; i++) {
        printf("%d %s\n", i, words[i]);
    }

    size_t size = strlen("gopher");
    if (size > 5) {
        printf("long word: %zu\n", size);
    }

    // C's switch works on integers only, so the strings become an if chain.
    const char *days[] = {"sat", "mon"};
    for (int i = 0; i < 2; i++) {
        const char *day = days[i];
        if (strcmp(day, "sat") == 0 || strcmp(day, "sun") == 0) {
            printf("%s weekend\n", day);
        } else {
            printf("%s weekday\n", day);
        }
    }
    return 0;
}
