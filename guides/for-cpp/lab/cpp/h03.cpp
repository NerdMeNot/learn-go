// The C++ habit: operator[] trusts the index. Reading past the end is
// undefined behaviour; .at() is the checked form, and throws.
#include <iostream>
#include <stdexcept>
#include <vector>

int main() {
    std::vector<int> v{10, 20, 30};
    int i = 3;
    std::cout << "v[3] = " << v[i] << "\n";
    try {
        std::cout << v.at(i) << "\n";
    } catch (const std::out_of_range& e) {
        std::cout << "at(3) threw std::out_of_range\n";
    }
}
