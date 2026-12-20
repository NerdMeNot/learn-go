#include <stdio.h>

// C has no strings to join and no multiple results: the caller passes a buffer
// and pointers to fill in.
void greet(const char *name, char *out, size_t size) {
    snprintf(out, size, "Hello, %s!", name);
}

void divide(int a, int b, int *q, int *r) {
    *q = a / b;
    *r = a % b;
}

int main(void) {
    char buf[64];
    greet("Ada", buf, sizeof buf);
    printf("%s\n", buf);

    int total = 0;
    for (int n = 1; n <= 4; n++) {
        total += n;
    }
    printf("total: %d\n", total);

    int q, r;
    divide(17, 5, &q, &r);
    printf("17 / 5 = %d remainder %d\n", q, r);

    const char *names[] = {"Ada", "Grace"};
    for (int i = 0; i < 2; i++) {
        if (i > 0) {
            printf("then %s\n", names[i]);
        } else {
            printf("first %s\n", names[i]);
        }
    }
    return 0;
}
