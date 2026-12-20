#include <stdbool.h>
#include <stdio.h>

// Globals start at zero; a local without "= 0" holds whatever was in memory.
int count;
double price;
const char *name;
bool done;

int main(void) {
    printf("count=%d price=%g name=%s done=%d\n", count, price, name ? name : "NULL", done);

    int n = 7;
    double half = (double)n / 2; // n / 2 would be integer division, 3
    printf("half: %g\n", half);
    printf("back to int: %d\n", (int)half);
    char text[32];
    snprintf(text, sizeof text, "%d items", n);
    printf("as text: %s\n", text);
    return 0;
}
