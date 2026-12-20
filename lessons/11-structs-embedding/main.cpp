#include <iostream>

struct Point {
    int x, y;
    bool operator==(const Point&) const = default; // C++20
};

int main() {
    Point p{.x = 1, .y = 2};
    Point q = p; // q is a copy of every field
    q.x = 10;

    std::cout << "p: {" << p.x << " " << p.y << "}\n";
    std::cout << "q: {" << q.x << " " << q.y << "}\n";
    std::cout << "p == Point{1, 2}: " << std::boolalpha << (p == Point{1, 2}) << "\n";
}
