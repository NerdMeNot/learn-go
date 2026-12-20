#include <errno.h>
#include <stdio.h>
#include <stdlib.h>

/* No exceptions: return a status code, and the result through a pointer. */
enum { OK = 0, ERR_SYNTAX, ERR_OUT_OF_RANGE };

int parse_port(const char *s, int *port) {
    char *end;
    errno = 0;
    long n = strtol(s, &end, 10);
    if (end == s || *end != '\0' || errno != 0) return ERR_SYNTAX;
    if (n < 1 || n > 65535) return ERR_OUT_OF_RANGE;
    *port = (int)n;
    return OK;
}

int main(void) {
    const char *inputs[] = {"8080", "eighty", "70000"};
    for (int i = 0; i < 3; i++) {
        int port;
        int rc = parse_port(inputs[i], &port);
        if (rc == ERR_OUT_OF_RANGE) printf("out of range: parse port \"%s\"\n", inputs[i]);
        else if (rc != OK) printf("error: parse port \"%s\": invalid syntax\n", inputs[i]);
        else printf("port: %d\n", port);
    }
    return 0;
}
