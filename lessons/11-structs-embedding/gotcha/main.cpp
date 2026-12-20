#include <iostream>
#include <string>
#include <vector>

struct User {
    std::string name;
    bool active = false;
};

int main() {
    std::vector<User> users{{"ana"}, {"bo"}};
    for (auto u : users) {
        u.active = true;
    }
    for (const auto& u : users) {
        std::cout << "{" << u.name << " " << std::boolalpha << u.active << "} ";
    }
    std::cout << "\n";
}
