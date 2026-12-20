#include <stdio.h>
#include <string.h>

int main(void) {
    const char *team[] = {"ana", "bo", "cy", "di"};
    size_t n = 4;
    // Removing in place, as Go's slices.Delete does: shift the tail left by one.
    memmove(&team[1], &team[2], (n - 2) * sizeof team[0]);
    size_t rota_len = n - 1;
    printf("rota:");
    for (size_t i = 0; i < rota_len; i++) printf(" \"%s\"", team[i]);
    printf("\nteam:");
    for (size_t i = 0; i < n; i++) printf(" \"%s\"", team[i]);
    printf("\n");
    return 0;
}
