#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#include <stdio.h>

struct Loose { bool active; int64_t id; bool admin; };  // the order you write is the order in memory
struct Tight { int64_t id; bool active; bool admin; };

int main(void) {
    printf("Loose: %zu bytes; id at offset %zu\n", sizeof(struct Loose), offsetof(struct Loose, id));
    printf("Tight: %zu bytes; id at offset %zu\n", sizeof(struct Tight), offsetof(struct Tight, id));
    return 0;
}
