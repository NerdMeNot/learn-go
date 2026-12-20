// The C++ habit: keep a reference to an element, then push_back. If the vector
// has to grow, it moves its elements and the reference dangles.
#include <iostream>
#include <vector>

int main() {
    std::vector<int> v{1, 2, 3};
    int& first = v[0];
    v.push_back(4);  // capacity was 3: reallocates
    first = 100;     // writes into freed memory
    std::cout << "v[0] = " << v[0] << "\n";
}
