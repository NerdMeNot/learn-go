#include <assert.h>
#include <stdio.h>
#include <string.h>
#include <time.h>

// C has no test framework or fake clock in its library: the cache calls a clock
// function through a pointer, and the test points it at one it moves by hand.
typedef double (*clock_fn)(void);

struct cache {
    double ttl;
    clock_fn now;
    char value[32];
    double expires;
};

static void cache_set(struct cache *c, const char *v) {
    snprintf(c->value, sizeof c->value, "%s", v);
    c->expires = c->now() + c->ttl;
}

static const char *cache_get(struct cache *c) {
    return c->now() <= c->expires ? c->value : NULL;
}

static double fake_now = 1000.0;
static double fake_clock(void) { return fake_now; }

int main(void) {
    struct cache c = {.ttl = 600, .now = fake_clock};
    cache_set(&c, "ana");
    fake_now += 600;
    assert(cache_get(&c) && strcmp(cache_get(&c), "ana") == 0);
    fake_now += 0.001;
    assert(cache_get(&c) == NULL);
    printf("ok: cache expiry\n");
    return 0;
}
