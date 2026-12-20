#include <stdio.h>
#include <string.h>

// One buffer reused by every call, as asctime and strerror's static buffers are.
static char buf[64];

static const char *greeting(const char *name) {
    snprintf(buf, sizeof buf, "hello, %s", name);
    return buf; // a pointer to the shared buffer, not a copy
}

int main(void) {
    const char *first = greeting("ana");
    const char *second = greeting("bo");
    printf("%s\n%s\n", first, second);
    return 0;
}
