#include <cstdio>
#include <string>
#include <variant>
#include <vector>

// std::variant lists the types it may hold; std::visit picks the overload.
using Value = std::variant<std::monostate, int, std::string, std::vector<int>, double>;

template <class... Fs> struct overloaded : Fs... { using Fs::operator()...; };

std::string describe(const Value &v) {
    return std::visit(overloaded{
        [](std::monostate) { return std::string("nothing"); },
        [](int x) { return "int " + std::to_string(x) + ", doubled " + std::to_string(x * 2); },
        [](const std::string &s) { return "string \"" + s + "\", " + std::to_string(s.size()) + " bytes"; },
        [](const std::vector<int> &xs) { return "slice of " + std::to_string(xs.size()) + " ints"; },
        [](double d) { char b[32]; std::snprintf(b, sizeof b, "something else: %g", d); return std::string(b); },
    }, v);
}

int main() {
    for (const Value &v : std::vector<Value>{42, std::string("héllo"), std::vector<int>{1, 2, 3}, std::monostate{}, 2.5}) {
        std::printf("%s\n", describe(v).c_str());
    }

    Value v = std::string("hi");
    auto *s = std::get_if<std::string>(&v); // nullptr if it holds something else
    std::printf("string? %s %s\n", s ? s->c_str() : "", s ? "true" : "false");
    auto *n = std::get_if<int>(&v);
    std::printf("int? %d %s\n", n ? *n : 0, n ? "true" : "false");
}
