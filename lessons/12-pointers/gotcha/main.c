#include <stdio.h>
#include <string.h>

struct User {
    const char *name;
    int age;
};

/* find returns the user with that name, or NULL when there is none. */
static struct User *find(struct User *users, int n, const char *name) {
    for (int i = 0; i < n; i++) {
        if (strcmp(users[i].name, name) == 0) {
            return &users[i];
        }
    }
    return NULL;
}

int main(void) {
    struct User users[] = {{"ana", 30}, {"bo", 25}};
    printf("ana is %d\n", find(users, 2, "ana")->age);
    fflush(stdout);
    printf("cy is %d\n", find(users, 2, "cy")->age);
    return 0;
}
