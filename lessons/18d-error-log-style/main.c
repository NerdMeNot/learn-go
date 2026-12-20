#include <errno.h>
#include <stdio.h>
#include <string.h>

/* Returns the number of bytes read, or -1 with errno set. */
static long load_config(const char *path, char *buf, size_t size) {
    FILE *f = fopen(path, "rb");
    if (!f) return -1;
    size_t n = fread(buf, 1, size, f);
    fclose(f);
    return (long)n;
}

int main(void) {
    char buf[4096];
    long n = load_config("app.json", buf, sizeof buf);
    if (n < 0 && errno == ENOENT) {
        printf("level=WARN msg=\"using default config\" err=\"load config: open app.json: %s\"\n", strerror(errno));
        n = 2;
    } else if (n < 0) {
        printf("level=ERROR msg=\"cannot start\" err=\"%s\"\n", strerror(errno));
        return 1;
    }
    printf("level=INFO msg=started config_bytes=%ld port=8080\n", n);
    return 0;
}
