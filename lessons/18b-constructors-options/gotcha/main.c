#include <stdio.h>

struct sharder {
    int n;
};

/* The "constructor": returns 0 on success, -1 if n is not at least 1. */
int sharder_init(struct sharder *s, int n) {
    if (n < 1) return -1;
    s->n = n;
    return 0;
}

int sharder_shard(const struct sharder *s, int key) { return key % s->n; }

struct cache {
    struct sharder sharder;
};

int main(void) {
    struct sharder s;
    sharder_init(&s, 4);
    printf("shard: %d\n", sharder_shard(&s, 10));

    struct cache c = {0}; /* zeroed, and sharder_init never ran */
    printf("shard: %d\n", sharder_shard(&c.sharder, 10));
    return 0;
}
