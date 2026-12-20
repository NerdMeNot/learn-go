#include <algorithm>
#include <cctype>
#include <iostream>
#include <sstream>
#include <string>
#include <vector>

std::vector<std::string> words(const std::string &s) {
    std::vector<std::string> out;
    std::istringstream in(s);
    for (std::string w; in >> w;) {
        std::ranges::transform(w, w.begin(), [](unsigned char c) { return std::tolower(c); });
        out.push_back(w);
    }
    return out;
}

int main() {
    std::vector<std::pair<std::string, std::vector<std::string>>> cases{{"Go Test", {"go", "test"}}, {"", {}}};
    for (const auto &[given, want] : cases)
        std::cout << "words(\"" << given << "\"): " << words(given).size() << " words, same? " << std::boolalpha << (words(given) == want) << "\n";
}
