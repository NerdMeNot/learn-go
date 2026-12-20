#include <stdio.h>
#include <string.h>

#define MAX_OWNER_LEN 20 /* macros in UPPER_CASE */

/* No namespaces: every public name carries a prefix, as in account_owner. */
struct account {
    int id;
    char owner[MAX_OWNER_LEN + 1];
};

const char *account_owner(const struct account *a) { return a->owner; }

int account_set_owner(struct account *a, const char *name) {
    if (strlen(name) > MAX_OWNER_LEN) return -1;
    strcpy(a->owner, name);
    return 0;
}

static struct account accounts[] = {{7, ""}}; /* static: private to this file */

struct account *store_find(int id) {
    for (size_t i = 0; i < sizeof accounts / sizeof accounts[0]; i++)
        if (accounts[i].id == id) return &accounts[i];
    return NULL; /* the caller has to know NULL means "not found" */
}

int main(void) {
    struct account *a = store_find(7);
    account_set_owner(a, "Ana");
    printf("owner: %s\n", account_owner(a));
    printf("too long: %d\n", account_set_owner(a, "Anastasia Konstantinova"));
    printf("find 8: %s\n", store_find(8) == NULL ? "NULL (not found)" : "found");
    return 0;
}
