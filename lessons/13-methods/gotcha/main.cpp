#include <iostream>

struct Cart {
    int items = 0;
    int total = 0;

    void add(int price) {
        items++;
        total += price;
    }
};

int main() {
    Cart cart;
    cart.add(12);
    cart.add(3);
    std::cout << "items: " << cart.items << " total: " << cart.total << "\n";
}
