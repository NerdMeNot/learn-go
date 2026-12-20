// The C++ habit: a template uses > and compiles for every T that has one.
#include <iostream>
#include <string>

template <typename T>
T max_of(T a, T b) { return a > b ? a : b; }

int main() {
    std::cout << max_of(3, 7) << "\n";
    std::cout << max_of(std::string("pear"), std::string("apple")) << "\n";
}
