#include <stdio.h>
#include <stdlib.h>
#include <string.h>

// A growable list of strings, kept by hand: pointer, length, capacity.
typedef struct { const char **data; size_t len, cap; } list;

static void push(list *l, const char *s) {
    if (l->len == l->cap) {
        l->cap = l->cap ? 2 * l->cap : 4;
        l->data = realloc(l->data, l->cap * sizeof *l->data);
    }
    l->data[l->len++] = s;
}

static void print(const char *label, const list *l) {
    printf("%s[", label);
    for (size_t i = 0; i < l->len; i++) printf(i ? " %s" : "%s", l->data[i]);
    printf("]");
}

int main(void) {
    list queue = {0};
    push(&queue, "a"); push(&queue, "b"); push(&queue, "c");
    print("queue: ", &queue);
    printf(" len: %zu\n", queue.len);

    const char *next = queue.data[0]; // drop the first element
    memmove(queue.data, queue.data + 1, --queue.len * sizeof *queue.data);
    printf("next: %s ", next);
    print("rest: ", &queue);
    printf("\n");

    push(&queue, "d"); push(&queue, "e");
    print("queue: ", &queue);
    printf("\n");

    list backup = {malloc(queue.len * sizeof *queue.data), queue.len, queue.len};
    memcpy(backup.data, queue.data, queue.len * sizeof *queue.data);
    queue.data[0] = "B";
    print("queue: ", &queue);
    print(" backup: ", &backup);
    printf("\n");

    memmove(queue.data + 1, queue.data + 2, (queue.len - 2) * sizeof *queue.data);
    queue.len--;
    print("after delete: ", &queue);
    printf("\n");
    free(queue.data);
    free(backup.data);
    return 0;
}
