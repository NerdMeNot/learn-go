#include <stdio.h>
#include <stdlib.h>
#include <string.h>

int main(void) {
    char *name = malloc(16);
    if (name == NULL) {
        return 1;
    }
    strcpy(name, "ada");
    free(name);
    /* The memory is gone, but the pointer still points at it. */
    printf("name = %s\n", name);
    return 0;
}
