#include <stdio.h>
#include <string.h>

/* No generics: a macro writes one function per type. */
#define DEFINE_LARGEST(T, NAME, GREATER)          \
    T NAME(const T *xs, size_t n) {               \
        T best = xs[0];                           \
        for (size_t i = 1; i < n; i++)            \
            if (GREATER(xs[i], best)) best = xs[i]; \
        return best;                              \
    }

#define INT_GT(a, b) ((a) > (b))
#define STR_GT(a, b) (strcmp((a), (b)) > 0)
DEFINE_LARGEST(int, largest_int, INT_GT)
DEFINE_LARGEST(const char *, largest_str, STR_GT)

/* A stack of strings; another type would need another struct (or void *). */
typedef struct {
    const char *items[16];
    size_t len;
} StrStack;

void push(StrStack *s, const char *x) { s->items[s->len++] = x; }
int pop(StrStack *s, const char **out) {
    if (s->len == 0) return 0;
    *out = s->items[--s->len];
    return 1;
}

int main(void) {
    int nums[] = {3, 9, 4};
    const char *words[] = {"pear", "apple", "fig"};
    printf("largest int: %d\n", largest_int(nums, 3));
    printf("largest string: %s\n", largest_str(words, 3));

    StrStack s = {0};
    const char *top = "";
    push(&s, "a");
    push(&s, "b");
    int ok = pop(&s, &top);
    printf("pop: %s %d\n", top, ok);
    pop(&s, &top);
    top = "";
    ok = pop(&s, &top);
    printf("pop on empty: \"%s\" %d\n", top, ok);
    return 0;
}
