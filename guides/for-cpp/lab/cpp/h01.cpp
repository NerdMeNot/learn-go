// The C++ habit: call the parser, let a bad input throw, catch it further up.
#include <iostream>
#include <stdexcept>
#include <string>

int parse(const std::string& s) { return std::stoi(s); }

int main() {
    try {
        int n = parse("abc");
        std::cout << "n = " << n << "\n";
    } catch (const std::invalid_argument& e) {
        std::cout << "caught std::invalid_argument: " << e.what() << "\n";
    }
}
