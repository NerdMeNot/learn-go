#include <iostream>
#include <string>
#include <vector>

void print(const char *label, const std::vector<std::string> &v) {
    std::cout << label;
    for (const auto &s : v) std::cout << " \"" << s << "\"";
    std::cout << " (size " << v.size() << ")\n";
}

int main() {
    std::vector<std::string> team{"ana", "bo", "cy", "di"};
    std::vector<std::string> rota = team; // copying a vector copies its elements
    rota.erase(rota.begin() + 1);
    print("rota:", rota);
    print("team:", team);
}
