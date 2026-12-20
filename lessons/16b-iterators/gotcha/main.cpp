#include <functional>
#include <iostream>
#include <memory>

struct Tree {
    int val;
    std::unique_ptr<Tree> left, right;

    // Push style, like Go: visit returns false to stop.
    void walk(const std::function<bool(int)>& visit) const {
        if (left) left->walk(visit);
        if (!visit(val)) return;  // checked here...
        if (right) right->walk(visit);
    }
};

std::unique_ptr<Tree> node(int v, std::unique_ptr<Tree> l = nullptr, std::unique_ptr<Tree> r = nullptr) {
    return std::make_unique<Tree>(Tree{v, std::move(l), std::move(r)});
}

int main() {
    int calls = 0;
    auto tree = node(4, node(2, node(1), node(3)), node(6, node(5), node(7)));
    tree->walk([&](int v) {
        calls++;
        if (v > 2) return false;  // "break"
        std::cout << "v: " << v << "\n";
        return true;
    });
    std::cout << "done, visitor called " << calls << " times\n";
}
