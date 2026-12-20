#include <iostream>
#include <string>

int main() {
    int count{}; // {} gives the zero value; a plain "int count;" is indeterminate
    double price{};
    std::string name; // a std::string starts empty
    bool done{};
    std::cout << "count=" << count << " price=" << price << " name=\"" << name << "\" done=" << done << "\n";

    int n = 7;
    double half = static_cast<double>(n) / 2; // n / 2 would be integer division, 3
    std::cout << "half: " << half << "\n";
    std::cout << "back to int: " << static_cast<int>(half) << "\n";
    std::cout << "as text: " << std::to_string(n) + " items" << "\n";
}
