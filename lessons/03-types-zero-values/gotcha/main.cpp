#include <cstdint>
#include <iostream>
#include <string>

struct Plan {
    std::string name;
    std::int32_t days;
};

int main() {
    Plan p{"monthly", 30};
    std::int32_t ms = p.days * 24 * 60 * 60 * 1000;
    std::cout << "trial length in ms: " << ms << "\n";
}
