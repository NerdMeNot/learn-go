#include <malloc.h>
#include <stdarg.h>
#include <stdio.h>

static int debug_on = 0; // debug logging is off

static void debugf(const char *format, ...) {
    if (!debug_on) return;
    va_list args;
    va_start(args, format);
    vfprintf(stderr, format, args);
    va_end(args);
}

int main(void) {
    size_t before = mallinfo2().uordblks; // bytes in use by malloc
    for (int id = 1000; id < 2000; id++) debugf("processing order %d\n", id);
    printf("bytes malloc'd by 1,000 calls: %zu\n", mallinfo2().uordblks - before);
    return 0;
}
