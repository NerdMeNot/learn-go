#include <array>
#include <iostream>
#include <span>
#include <vector>

static void print(const char *label, std::span<const int> a) {
    std::cout << label << "[";
    for (size_t i = 0; i < a.size(); i++) std::cout << (i ? " " : "") << a[i];
    std::cout << "]";
}

int main() {
    std::array<int, 7> week{}; // the length is part of the type, as in Go
    week[0] = 3;
    print("week: ", week);
    std::cout << " len: " << week.size() << "\n";

    std::vector<int> scores{90, 85, 77};
    scores.push_back(60);
    print("scores: ", scores);
    std::cout << " len: " << scores.size() << "\n";
    print("first two: ", std::span(scores).first(2)); // a span is a view, like a Go slice
    std::cout << "\nlast: " << scores.back() << "\n";

    int total = 0;
    for (int s : scores) total += s;
    std::cout << "total: " << total << "\n";
}
