#include <iostream>
#include <string>
#include <vector>

// A scope guard: runs a function when it goes out of scope.
template <typename F>
struct Defer {
    F f;
    ~Defer() { f(); }
};

void process(const std::vector<std::string>& items) {
    int count = 0;
    Defer report{[&count] { std::cout << "processed " << count << " items\n"; }};
    for (const auto& item : items) {
        std::cout << "item: " << item << "\n";
        count++;
    }
}

int main() {
    process({"a", "b", "c"});
}
