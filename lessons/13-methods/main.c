#include <stdio.h>

// C has no methods: functions take the struct, by value to read it and
// by pointer to change it. Go's receivers are the same choice.
typedef double celsius;

double fahrenheit(celsius c) { return c * 9 / 5 + 32; }

struct counter {
    const char *name;
    int n;
};

void counter_describe(struct counter c, char *buf, size_t size) {
    snprintf(buf, size, "%s=%d", c.name, c.n);
}

void counter_add(struct counter *c, int k) { c->n += k; }

int main(void) {
    celsius boiling = 100;
    printf("boiling: %g\n", fahrenheit(boiling));

    struct counter c = {"visits", 0};
    counter_add(&c, 2); // C needs the & written out
    counter_add(&c, 3);
    char buf[32];
    counter_describe(c, buf, sizeof buf);
    printf("counter: %s\n", buf);
    return 0;
}
