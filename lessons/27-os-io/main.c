#include <errno.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

int main(void) {
    FILE *w = fopen("notes.txt", "w");
    if (!w) { perror("write"); return 1; }
    fputs("buy milk\ncall ana\n\nfix bike\n", w);
    if (fclose(w) != 0) { perror("close"); return 1; }

    FILE *f = fopen("notes.txt", "rb"); // the whole file at once
    fseek(f, 0, SEEK_END);
    long size = ftell(f);
    rewind(f);
    char *data = malloc(size);
    fread(data, 1, size, f);
    int lines = 0;
    for (long i = 0; i < size; i++) lines += data[i] == '\n';
    printf("%ld bytes, %d lines\n", size, lines);
    free(data);

    rewind(f); // or a line at a time
    char line[256];
    for (int n = 1; fgets(line, sizeof line, f); n++) {
        line[strcspn(line, "\n")] = '\0';
        if (line[0]) printf("%d: %s\n", n, line);
    }
    fclose(f);

    if (!fopen("missing.txt", "r")) {
        printf("missing.txt: %s\n", strerror(errno));
        printf("does not exist? %s\n", errno == ENOENT ? "true" : "false");
    }
    return 0;
}
