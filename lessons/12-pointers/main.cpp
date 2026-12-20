#include <iostream>

void double_it(int* n) {
    *n *= 2; // change the int that n points at
}

int main() {
    int x = 21;
    int* p = &x; // p holds the address of x

    std::cout << "x: " << x << "  *p: " << *p << "\n";
    *p = 22;
    std::cout << "x after *p = 22: " << x << "\n";

    double_it(&x);
    std::cout << "x after double_it(&x): " << x << "\n";

    int* none = nullptr;
    std::cout << "none == nullptr: " << std::boolalpha << (none == nullptr) << "\n";
}
