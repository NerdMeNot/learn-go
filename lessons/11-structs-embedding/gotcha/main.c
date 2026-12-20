#include <stdio.h>

struct User {
    const char *name;
    int active;
};

int main(void) {
    struct User users[] = {{"ana", 0}, {"bo", 0}};
    for (int i = 0; i < 2; i++) {
        users[i].active = 1; /* C has no for-each: you index the array */
    }
    for (int i = 0; i < 2; i++) {
        printf("{%s %d} ", users[i].name, users[i].active);
    }
    printf("\n");
    return 0;
}
