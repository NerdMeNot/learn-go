#include <cassert>
#include <cctype>
#include <iostream>
#include <string>
#include <vector>

// C++ has no test framework in its standard library (GoogleTest and Catch2 are the usual
// ones); assert() stands in. std::isalnum works on single bytes: ASCII only here.
std::string slug(const std::string &title) {
    std::string out;
    bool gap = false;
    for (unsigned char c : title) {
        if (!std::isalnum(c)) { gap = true; continue; }
        if (gap && !out.empty()) out += '-';
        out += static_cast<char>(std::tolower(c));
        gap = false;
    }
    return out;
}

int main() {
    struct Case { std::string name, in, want; };
    std::vector<Case> cases{
        {"simple", "Hello, World!", "hello-world"},
        {"extra spaces", "  Go   testing  ", "go-testing"},
        {"empty", "", ""},
    };
    for (const auto &c : cases) {
        assert(slug(c.in) == c.want);
        std::cout << "ok: " << c.name << "\n";
    }
}
