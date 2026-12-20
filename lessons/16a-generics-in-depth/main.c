#include <stdbool.h>
#include <stdio.h>

// C has no generics: each step is a loop written for this one struct type.
typedef struct {
    const char *id;
    int amount;
    bool paid;
} Invoice;

static bool is_paid(const Invoice *i) { return i->paid; }

int main(void) {
    Invoice invoices[] = {
        {"INV-1", 120, true},
        {"INV-2", 80, false},
        {"INV-3", 230, true},
    };
    int n = sizeof invoices / sizeof invoices[0];

    int paid = 0;
    for (int i = 0; i < n; i++) {
        if (is_paid(&invoices[i])) {
            paid += invoices[i].amount;
        }
    }
    printf("paid total: %d\n", paid);

    printf("ids: [");
    for (int i = 0; i < n; i++) {
        printf(i ? " %s" : "%s", invoices[i].id);
    }
    printf("]\n");
    return 0;
}
