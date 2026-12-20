#include <stdio.h>
#include <string.h>

struct user {
    const char *name;
    int age;
};

static struct user users[] = {{"ada", 36}, {"linus", 29}};

/* Returns NULL when there is no such user. */
static struct user *find(const char *name) {
    for (size_t i = 0; i < sizeof users / sizeof users[0]; i++) {
        if (strcmp(users[i].name, name) == 0) {
            return &users[i];
        }
    }
    return NULL;
}

int main(void) {
    struct user *u = find("grace");
    printf("looking up grace\n");
    fflush(stdout);
    printf("age %d\n", u->age); /* no check for NULL */
    return 0;
}
