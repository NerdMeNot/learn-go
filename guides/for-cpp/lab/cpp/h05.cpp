// The C++ habit: assigning a vector copies its elements.
#include <iostream>
#include <vector>

int main() {
    std::vector<int> a{1, 2, 3};
    auto b = a;  // a full copy
    b[0] = 99;
    std::cout << "a[0] = " << a[0] << ", b[0] = " << b[0] << "\n";
}
