// Parse a number from input, and report the failure: with an exception, then std::expected.
#include <charconv>
#include <expected>
#include <iostream>
#include <stdexcept>
#include <string>
#include <string_view>

std::expected<int, std::string> parse(std::string_view s) {
    int n{};
    auto [end, ec] = std::from_chars(s.data(), s.data() + s.size(), n);
    if (ec != std::errc{} || end != s.data() + s.size()) {
        return std::unexpected("not a number: " + std::string(s));
    }
    return n;
}

int main() {
    for (std::string s : {"42", "forty-two"}) {
        try {
            int n = std::stoi(s);
            std::cout << '"' << s << "\": stoi got " << n << '\n';
        } catch (const std::invalid_argument& e) {
            std::cout << '"' << s << "\": stoi threw invalid_argument: " << e.what() << '\n';
        }

        if (auto r = parse(s)) {
            std::cout << "  expected: got " << *r << '\n';
        } else {
            std::cout << "  expected: failed: " << r.error() << '\n';
        }
    }
}
