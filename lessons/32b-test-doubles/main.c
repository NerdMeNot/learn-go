#include <assert.h>
#include <stdio.h>
#include <string.h>

// C's usual seam is a function pointer (or a different .c file at link time).
typedef int (*send_fn)(void *ctx, const char *to, const char *subject);

static int welcome(send_fn send, void *ctx, const char *users[], int n) {
    for (int i = 0; i < n; i++)
        if (send(ctx, users[i], "Welcome!") != 0) return -1;
    return 0;
}

struct spy { const char *sent[8]; int n; };

static int spy_send(void *ctx, const char *to, const char *subject) {
    (void)subject;
    struct spy *s = ctx;
    s->sent[s->n++] = to;
    return 0;
}

int main(void) {
    const char *users[] = {"ana@example.com", "bo@example.com"};
    struct spy s = {0};
    assert(welcome(spy_send, &s, users, 2) == 0);
    assert(s.n == 2 && strcmp(s.sent[1], "bo@example.com") == 0);
    printf("ok: sent to %s, %s\n", s.sent[0], s.sent[1]);
    return 0;
}
