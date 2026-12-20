#include <stdio.h>

struct spy { int sent; };

// The spy is passed by value, as Go passes a value receiver: send changes a copy.
static void send(struct spy s, const char *to) {
    (void)to;
    s.sent++;
}

static void welcome(struct spy s, const char *users[], int n) {
    for (int i = 0; i < n; i++) send(s, users[i]);
}

int main(void) {
    const char *users[] = {"ana@example.com", "bo@example.com"};
    struct spy s = {0};
    welcome(s, users, 2);
    printf("mails sent: %d\n", s.sent);
    return 0;
}
