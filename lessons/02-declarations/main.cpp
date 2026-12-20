#include <iostream>
#include <string>
#include <utility>

int main() {
    int count = 0; // without "= 0", a local int's value is indeterminate
    auto name = std::string("Ada");
    std::string city = "London";

    int x = 1, y = 2;
    std::swap(x, y);

    count = count + 1;
    std::cout << "count: " << count << "\n";
    std::cout << "name: " << name << " city: " << city << "\n";
    std::cout << "x: " << x << " y: " << y << "\n";
}
