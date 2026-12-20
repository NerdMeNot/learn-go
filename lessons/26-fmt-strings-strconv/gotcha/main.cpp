#include <iostream>

struct Celsius { double value; };

std::ostream &operator<<(std::ostream &os, const Celsius &c) {
    return os << c << "°C";
}

int main() {
    Celsius t{21.5};
    std::cout << "now: " << t << "\n";
}
