#define _DEFAULT_SOURCE
#include <assert.h>
#include <errno.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

// C has no test framework or temporary-folder helper in its library; mkdtemp() is POSIX.
// This reads only the port, to keep it short.
static int load_port(const char *path, int *port) {
    FILE *f = fopen(path, "r");
    if (!f) return -1;
    char line[256];
    *port = 0;
    while (fgets(line, sizeof line, f)) {
        if (line[0] == '#' || line[0] == '\n') continue;
        if (sscanf(line, " port = %d", port) == 1) break;
    }
    fclose(f);
    return 0;
}

int main(void) {
    char dir[] = "/tmp/app-XXXXXX";
    assert(mkdtemp(dir) != NULL);
    char path[64];
    snprintf(path, sizeof path, "%s/app.conf", dir);
    FILE *f = fopen(path, "w");
    fputs("# shop settings\nport = 8080\nname = shop\n", f);
    fclose(f);

    int port;
    assert(load_port(path, &port) == 0 && port == 8080);
    puts("ok: loads a config");
    char missing[64];
    snprintf(missing, sizeof missing, "%s/missing.conf", dir);
    assert(load_port(missing, &port) == -1 && errno == ENOENT);
    puts("ok: missing file");

    unlink(path); // the teardown is yours to write, and to remember
    rmdir(dir);
    return 0;
}
