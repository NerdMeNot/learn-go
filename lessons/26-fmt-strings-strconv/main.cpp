#include <format>
#include <iostream>
#include <sstream>
#include <string>
#include <vector>

struct Point { int x, y; };

static std::string trim(const std::string &s) {
    auto a = s.find_first_not_of(' '), b = s.find_last_not_of(' ');
    return a == std::string::npos ? "" : s.substr(a, b - a + 1);
}

int main() {
    Point p{3, 4};
    std::cout << std::format("{{{} {}}} Point\n", p.x, p.y);
    std::cout << std::format("[{:5.1f}] [{:<5}] [{:05}] \"{}\"\n", 3.14159, "go", 42, "hi");

    std::vector<std::string> parts;
    std::stringstream in("ana, 30 ,  Lisbon");
    for (std::string s; std::getline(in, s, ',');) parts.push_back(trim(s));
    std::cout << parts.size() << " " << parts[0] << "|" << parts[1] << "|" << parts[2] << "\n";

    int age = std::stoi(parts[1]);
    std::cout << "age: " << age + 1 << " null\n";

    try {
        std::stoi("thirty");
    } catch (const std::invalid_argument &e) {
        std::cout << "error: " << e.what() << "\n";
    }

    std::string b;
    for (int i = 0; i < 3; i++) b += std::to_string(i) + ";";
    std::cout << b << "\n";
}
