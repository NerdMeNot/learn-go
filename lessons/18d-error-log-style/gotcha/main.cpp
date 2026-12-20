#include <format>
#include <iostream>
#include <string>

int main() {
    std::string user = "ana";
    std::cout << std::format("user {} logged in\n", user);
}
