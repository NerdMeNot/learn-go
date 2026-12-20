// The C++ habit, gone wrong: return the address of a local. The local's
// storage ends with the function.
#include <iostream>

struct Point { int x, y; };

Point* make_point(int x, int y) {
    Point p{x, y};
    return &p;
}

int main() {
    Point* p = make_point(1, 2);
    std::cout << p->x << "\n";
}
