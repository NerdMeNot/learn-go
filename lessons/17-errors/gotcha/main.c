#include <errno.h>
#include <stdio.h>

/* Returns the open file, or NULL with errno saying why. */
FILE *load_config(const char *path) {
    return fopen(path, "rb"); /* no room for context: the reason is in errno */
}

int main(void) {
    FILE *f = load_config("app.json");
    if (!f && errno == ENOENT) {
        printf("no config file, using defaults\n");
        return 0;
    }
    if (!f) {
        perror("giving up");
        return 1;
    }
    fclose(f);
    return 0;
}
