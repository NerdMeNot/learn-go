#include <stdio.h>

struct cart {
    int items;
    int total;
};

// Takes the struct by value, as Go's value receiver does.
void cart_add(struct cart c, int price) {
    c.items++;
    c.total += price;
}

int main(void) {
    struct cart cart = {0, 0};
    cart_add(cart, 12);
    cart_add(cart, 3);
    printf("items: %d total: %d\n", cart.items, cart.total);
    return 0;
}
