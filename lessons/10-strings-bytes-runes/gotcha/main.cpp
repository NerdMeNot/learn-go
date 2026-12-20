#include <iostream>
#include <string>

std::string shorten(const std::string &s, size_t n) {
    if (s.size() <= n) return s;
    return s.substr(0, n) + "…";
}

int main() {
    for (std::string name : {"Ana Lima", "José Álvarez", "Zoë"}) {
        std::cout << shorten(name, 4) << "\n";
    }
}
