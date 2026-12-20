#include <stdio.h>

struct Node {
    int value;
};

struct Node *new_node(int v) {
    struct Node n = {v};
    return &n; /* the address of a local: gone when the function returns */
}

int main(void) {
    struct Node *a = new_node(1);
    printf("a: %d\n", a->value);
    return 0;
}
