#include <iostream>
#include <string>
#include <vector>

struct Celsius {
    double value = 0;
    void set(const std::string &s) { value = std::stod(s); }
};

// The vector holds Celsius values; out[i].set(s) calls set on each element in place.
template <typename T>
std::vector<T> parse_all(const std::vector<std::string> &xs) {
    std::vector<T> out(xs.size());
    for (std::size_t i = 0; i < xs.size(); i++) {
        out[i].set(xs[i]);
    }
    return out;
}

int main() {
    for (const auto &c : parse_all<Celsius>({"21.5", "19"})) {
        std::cout << c.value << " ";
    }
    std::cout << "\n";
}
