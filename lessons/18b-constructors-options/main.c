#include <stdio.h>
#include <stdlib.h>
#include <string.h>

struct server {
    char addr[64];
    int timeout_s;
};

/* A constructor by convention: allocate, check, fill in defaults. NULL means it failed. */
struct server *server_new(const char *addr, int timeout_s) {
    if (addr[0] == '\0' || strlen(addr) >= sizeof ((struct server *)0)->addr) return NULL;
    struct server *s = malloc(sizeof *s);
    if (s == NULL) return NULL;
    strcpy(s->addr, addr);
    s->timeout_s = timeout_s == 0 ? 30 : timeout_s;
    return s;
}

int main(void) {
    struct server *s = server_new("localhost:8080", 0);
    printf("server: %s %ds\n", s->addr, s->timeout_s);
    free(s);

    printf("error: %s\n", server_new("", 5) == NULL ? "server_new returned NULL" : "none");

    char b[64] = ""; /* zeroed storage, ready to use */
    strcat(b, "zeroed storage, ");
    strcat(b, "ready");
    printf("%s\n", b);
    return 0;
}
