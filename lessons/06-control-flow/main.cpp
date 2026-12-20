#include <iostream>
#include <string>
#include <vector>

int main() {
    for (int i = 0; i < 3; i++) {
        std::cout << i << " ";
    }
    std::cout << "\n";

    int n = 1;
    while (n < 100) {
        n *= 3;
    }
    std::cout << "n: " << n << "\n";

    std::vector<std::string> words{"go", "is", "fun"};
    for (size_t i = 0; i < words.size(); i++) {
        std::cout << i << " " << words[i] << "\n";
    }

    if (auto size = std::string("gopher").size(); size > 5) { // C++17's if with an initializer
        std::cout << "long word: " << size << "\n";
    }

    // switch works on integers only, so the strings become an if chain.
    for (const std::string day : {"sat", "mon"}) {
        if (day == "sat" || day == "sun") {
            std::cout << day << " weekend\n";
        } else {
            std::cout << day << " weekday\n";
        }
    }
}
