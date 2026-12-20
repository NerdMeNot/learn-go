#include <stdio.h>
#include <string.h>

int main(void) {
    FILE *w = fopen("app.log", "w");
    fputs("start\n", w);
    for (int i = 0; i < 100000; i++) fputc('x', w);
    fputs("\nend\n", w);
    fclose(w);

    int lines = 0;
    char buf[4096];
    FILE *f = fopen("app.log", "r");
    while (fgets(buf, sizeof buf, f)) lines++; // a long line comes back in pieces
    fclose(f);
    printf("lines: %d\n", lines);
    return 0;
}
