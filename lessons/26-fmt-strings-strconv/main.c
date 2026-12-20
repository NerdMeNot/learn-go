#include <errno.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

struct point { int x, y; };

static char *trim(char *s) {
    while (*s == ' ') s++;
    char *end = s + strlen(s);
    while (end > s && end[-1] == ' ') *--end = '\0';
    return s;
}

int main(void) {
    struct point p = {3, 4};
    printf("{%d %d} struct point\n", p.x, p.y);
    printf("[%5.1f] [%-5s] [%05d] \"%s\"\n", 3.14159, "go", 42, "hi");

    char line[] = "ana, 30 ,  Lisbon";
    char *parts[3];
    int n = 0;
    for (char *tok = strtok(line, ","); tok && n < 3; tok = strtok(NULL, ",")) parts[n++] = trim(tok);
    printf("%d %s|%s|%s\n", n, parts[0], parts[1], parts[2]);

    char *end;
    long age = strtol(parts[1], &end, 10);
    printf("age: %ld (rest: \"%s\")\n", age + 1, end);

    errno = 0;
    long bad = strtol("thirty", &end, 10);
    printf("error: %ld, nothing read: %s\n", bad, *end == 't' ? "yes" : "no");

    char b[16] = "";
    for (int i = 0; i < 3; i++) snprintf(b + strlen(b), sizeof b - strlen(b), "%d;", i);
    puts(b);
    return 0;
}
