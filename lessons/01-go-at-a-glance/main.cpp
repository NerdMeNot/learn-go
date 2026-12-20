#include <iostream>
#include <string>
#include <utility>
#include <vector>

std::string greet(const std::string &name) {
    return "Hello, " + name + "!";
}

std::pair<int, int> divide(int a, int b) {
    return {a / b, a % b};
}

int main() {
    std::cout << greet("Ada") << "\n";

    int total = 0;
    for (int n = 1; n <= 4; n++) {
        total += n;
    }
    std::cout << "total: " << total << "\n";

    auto [q, r] = divide(17, 5);
    std::cout << "17 / 5 = " << q << " remainder " << r << "\n";

    std::vector<std::string> names = {"Ada", "Grace"};
    for (size_t i = 0; i < names.size(); i++) {
        if (i > 0) {
            std::cout << "then " << names[i] << "\n";
        } else {
            std::cout << "first " << names[i] << "\n";
        }
    }
}
