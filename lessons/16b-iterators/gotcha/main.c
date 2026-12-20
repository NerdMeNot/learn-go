#include <stdbool.h>
#include <stdio.h>

struct tree {
    int val;
    struct tree *left, *right;
};

/* Push style, like Go: visit returns false to stop. */
static void walk(struct tree *t, bool (*visit)(int)) {
    if (t == NULL) return;
    walk(t->left, visit);
    if (!visit(t->val)) return; /* checked here... */
    walk(t->right, visit);
}

static int calls = 0;

static bool print_small(int v) {
    calls++;
    if (v > 2) return false; /* "break" */
    printf("v: %d\n", v);
    return true;
}

int main(void) {
    struct tree n1 = {1, NULL, NULL}, n3 = {3, NULL, NULL}, n5 = {5, NULL, NULL}, n7 = {7, NULL, NULL};
    struct tree n2 = {2, &n1, &n3}, n6 = {6, &n5, &n7};
    struct tree root = {4, &n2, &n6};
    walk(&root, print_small);
    printf("done, visitor called %d times\n", calls);
    return 0;
}
