#include <iostream>

// In C++ a small struct is returned by value, with no heap allocation unless you write
// `new` or use a container. `inline` is about linkage; the optimiser decides what to inline.
struct Point {
    int x, y;
};

inline Point new_point(int x, int y) { return {x, y}; }

[[gnu::noinline]] Point new_point_called(int x, int y) { return {x, y}; }

int main() {
    long sum = 0;
    for (int i = 0; i < 1000; i++) {
        Point a = new_point(i, 2), b = new_point_called(i, 2);
        sum += a.x + a.y + b.x + b.y;
    }
    std::cout << "sum: " << sum << " (no heap allocations: there is no new)\n";
}
