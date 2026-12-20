#include <stdint.h>
#include <stdio.h>

struct plan {
    const char *name;
    int32_t days;
};

int main(void) {
    struct plan p = {"monthly", 30};
    int32_t ms = p.days * 24 * 60 * 60 * 1000;
    printf("trial length in ms: %d\n", ms);
    return 0;
}
