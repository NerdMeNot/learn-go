#include <ctype.h>
#include <stdio.h>

// C returns one value: the second result goes out through a pointer.
static int divmod(int a, int b, int *rem) {
    *rem = a % b;
    return a / b;
}

// C's own variadic functions (stdarg.h) cannot count their arguments,
// so a sum takes a pointer and a length.
static int sum(const int *nums, int n) {
    int total = 0;
    for (int i = 0; i < n; i++) total += nums[i];
    return total;
}

static void shout_into(char *s) {
    for (; *s; s++) *s = (char)toupper((unsigned char)*s);
}

// No closures: the state lives in a struct the caller keeps.
struct counter { int count; };
static int next(struct counter *c) { return ++c->count; }

int main(void) {
    int r;
    int q = divmod(17, 5, &r);
    printf("17 / 5: %d remainder %d\n", q, r);

    printf("sum: %d %d\n", sum((int[]){1, 2, 3}, 3), sum(NULL, 0));
    int nums[] = {4, 5, 6};
    printf("sum of a slice: %d\n", sum(nums, 3));

    void (*shout)(char *) = shout_into; // a function pointer
    char word[] = "go";
    shout(word);
    printf("shout: %s\n", word);

    struct counter c = {0};
    next(&c);
    next(&c);
    printf("count: %d\n", next(&c));
    return 0;
}
