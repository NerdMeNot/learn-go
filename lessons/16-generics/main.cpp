#include <iostream>
#include <optional>
#include <string>
#include <vector>

template <typename T>
T largest(const std::vector<T>& xs) {
    T best = xs[0];
    for (size_t i = 1; i < xs.size(); i++)
        if (xs[i] > best) best = xs[i];
    return best;
}

template <typename T>
class Stack {
    std::vector<T> items;
public:
    void push(T x) { items.push_back(std::move(x)); }
    std::optional<T> pop() {
        if (items.empty()) return std::nullopt;
        T x = items.back();
        items.pop_back();
        return x;
    }
};

int main() {
    std::cout << "largest int: " << largest(std::vector<int>{3, 9, 4}) << "\n";
    std::cout << "largest string: " << largest(std::vector<std::string>{"pear", "apple", "fig"}) << "\n";

    Stack<std::string> s;
    s.push("a");
    s.push("b");
    std::cout << "pop: " << s.pop().value() << "\n";
    s.pop();
    std::cout << "pop on empty: " << (s.pop().has_value() ? "a value" : "nullopt") << "\n";
}
