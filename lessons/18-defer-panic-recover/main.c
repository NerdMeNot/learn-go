#include <stdio.h>
#include <string.h>

/* No defer and no exceptions: one exit label, and cleanup in reverse order by hand. */
const char *process(const char *name, const unsigned char *data, size_t len) {
    const char *err = NULL;
    printf("open %s\n", name);
    printf("lock\n");
    if (len < 4) { /* C would not stop at data[3]: the check is ours to write */
        err = "index 3 out of range";
        goto unlock;
    }
    printf("fourth byte: %d\n", data[3]);
unlock:
    printf("unlock\n");
    printf("close %s\n", name);
    return err;
}

int main(void) {
    const char *r = process("good.gif", (const unsigned char *)"GIF89a", 6);
    printf("result: %s\n", r ? r : "(none)");
    r = process("bad.gif", (const unsigned char *)"GI", 2);
    printf("result: %s\n", r ? r : "(none)");
    return 0;
}
