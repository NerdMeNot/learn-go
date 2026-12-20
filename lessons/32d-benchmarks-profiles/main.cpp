#include <chrono>
#include <iostream>
#include <sstream>
#include <string>

// C++ has no benchmark runner in the standard library; std::chrono around a loop stands in.
// (Google Benchmark is the usual library, with benchmark::DoNotOptimize.)
int count_fields(const std::string& s) {
    std::istringstream in(s);
    std::string w;
    int n = 0;
    while (in >> w) n++;
    return n;
}

int count_words(const std::string& s) {
    int n = 0;
    bool in_word = false;
    for (char c : s) {
        bool space = c == ' ' || c == '\n' || c == '\t';
        if (!space && !in_word) n++;
        in_word = !space;
    }
    return n;
}

int main() {
    std::string text;
    for (int i = 0; i < 100; i++) text += "the quick brown fox jumps over the lazy dog\n";
    using Fn = int (*)(const std::string&);
    for (auto [name, f] : {std::pair<const char*, Fn>{"count_fields", count_fields}, {"count_words", count_words}}) {
        int runs = 5000;
        long sink = 0;
        auto start = std::chrono::steady_clock::now();
        for (int i = 0; i < runs; i++) sink += f(text);
        auto ns = std::chrono::duration<double, std::nano>(std::chrono::steady_clock::now() - start).count() / runs;
        std::cout << name << ": " << static_cast<long>(ns) << " ns per call (" << runs << " runs, sink " << sink << ")\n";
    }
}
