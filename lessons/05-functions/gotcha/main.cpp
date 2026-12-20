#include <algorithm>
#include <iostream>
#include <vector>

// The nearest thing to Go's ...int: a vector, taken by value.
std::vector<int> scale(std::vector<int> scores) {
    int top = *std::max_element(scores.begin(), scores.end());
    for (auto &s : scores) s = s * 100 / top;
    return scores;
}

void print(const char *label, const std::vector<int> &xs) {
    std::cout << label << " [";
    for (size_t i = 0; i < xs.size(); i++) std::cout << (i ? " " : "") << xs[i];
    std::cout << "]\n";
}

int main() {
    std::vector<int> raw{30, 45, 60};
    auto pct = scale(raw);
    print("pct:", pct);
    print("raw:", raw);
}
