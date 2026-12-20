#include <stdio.h>
#include <string.h>

// C has no run-time types. The usual stand-in for "a value of any type"
// is a tagged union: the tag says which member is in use.
enum kind { NOTHING, INT, STRING, INTS, FLOAT };

struct value {
    enum kind kind;
    union {
        int i;
        const char *s;
        struct { const int *items; int len; } ints;
        double f;
    };
};

void describe(struct value v, char *buf, size_t size) {
    switch (v.kind) {
    case NOTHING: snprintf(buf, size, "nothing"); break;
    case INT: snprintf(buf, size, "int %d, doubled %d", v.i, v.i * 2); break;
    case STRING: snprintf(buf, size, "string \"%s\", %zu bytes", v.s, strlen(v.s)); break;
    case INTS: snprintf(buf, size, "slice of %d ints", v.ints.len); break;
    default: snprintf(buf, size, "something else: %g", v.f); break;
    }
}

int main(void) {
    static const int nums[] = {1, 2, 3};
    struct value values[] = {
        {.kind = INT, .i = 42},
        {.kind = STRING, .s = "héllo"},
        {.kind = INTS, .ints = {nums, 3}},
        {.kind = NOTHING},
        {.kind = FLOAT, .f = 2.5},
    };
    char buf[64];
    for (int i = 0; i < 5; i++) {
        describe(values[i], buf, sizeof buf);
        printf("%s\n", buf);
    }

    struct value v = {.kind = STRING, .s = "hi"};
    printf("string? %s %s\n", v.kind == STRING ? v.s : "", v.kind == STRING ? "true" : "false");
    printf("int? %d %s\n", v.kind == INT ? v.i : 0, v.kind == INT ? "true" : "false");
    return 0;
}
