#include <iostream>
#include <string>
#include <utility>
#include <vector>

// atoi_checked returns the number and an empty error, or 0 and a message.
std::pair<int, std::string> atoi_checked(const std::string &s) {
    try {
        size_t used = 0;
        int n = std::stoi(s, &used);
        if (used == s.size()) {
            return {n, ""};
        }
    } catch (const std::exception &) {
    }
    return {0, "not a number: \"" + s + "\""};
}

std::pair<int, std::string> sum(const std::vector<std::string> &fields) {
    int total = 0;
    std::string err;
    for (const auto &f : fields) {
        auto [n, err] = atoi_checked(f); // a new err, for this loop body only
        if (!err.empty()) {
            break;
        }
        total += n;
    }
    return {total, err};
}

int main() {
    auto [total, err] = sum({"10", "20", "x", "5"});
    std::cout << "total: " << total << "\n";
    std::cout << "err: \"" << err << "\"\n";
}
