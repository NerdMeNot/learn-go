#include <stdio.h>

int main(void) {
    int scores[3] = {90, 85, 77};
    int total = 0;
    /* The classic off-by-one: <= instead of <. */
    for (int i = 0; i <= 3; i++) {
        printf("scores[%d] = %d\n", i, scores[i]);
        total += scores[i];
    }
    printf("total = %d\n", total);
    return 0;
}
