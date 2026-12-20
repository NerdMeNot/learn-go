#include <stdio.h>

enum role { ADMIN, EDITOR, VIEWER };

struct user {
    const char *name;
    enum role role;
};

int main(void) {
    struct user u = {.name = "guest"}; // the role is set later, after sign-up
    if (u.role == ADMIN) {
        printf("%s can delete everything\n", u.name);
    } else {
        printf("%s has limited access\n", u.name);
    }
    return 0;
}
