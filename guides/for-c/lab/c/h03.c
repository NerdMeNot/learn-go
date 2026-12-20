#include <stdio.h>

int main(void) {
    int nums[3] = {10, 20, 30};
    int sum = 0;
    /* Walk the array with a pointer. */
    for (int *p = nums; p < nums + 3; p++) {
        sum += *p;
    }
    printf("sum = %d\n", sum);
    return 0;
}
