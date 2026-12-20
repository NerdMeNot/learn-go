#include <functional>
#include <iostream>
#include <string>
#include <vector>

// A callback that returns false to stop: the shape of a Go iterator.
// (C++23 adds std::generator for the coroutine form.)
void fib(const std::function<bool(int)>& yield) {
    int a = 0, b = 1;
    while (yield(a)) {
        int next = a + b;
        a = b;
        b = next;
    }
}

int main() {
    std::vector<int> small;
    fib([&](int n) {
        if (n > 50) return false;
        small.push_back(n);
        return true;
    });
    std::cout << "under 50: [";
    for (size_t i = 0; i < small.size(); i++) std::cout << (i ? " " : "") << small[i];
    std::cout << "]\n";

    std::vector<std::string> steps{"mix", "bake", "eat"};
    for (int i = steps.size() - 1; i >= 0; i--) std::cout << "undo " << i << " " << steps[i] << "\n";
}
