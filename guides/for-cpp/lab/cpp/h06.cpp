// The C++ habit: one name, several signatures, and a default argument.
#include <iostream>
#include <string>

std::string greet(const std::string& name, const std::string& greeting = "Hello") {
    return greeting + ", " + name;
}
std::string greet(int times) { return "hi x" + std::to_string(times); }

int main() {
    std::cout << greet("ana") << "\n";
    std::cout << greet("ana", "Hi") << "\n";
    std::cout << greet(3) << "\n";
}
