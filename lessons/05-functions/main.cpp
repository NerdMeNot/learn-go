#include <algorithm>
#include <functional>
#include <iostream>
#include <numeric>
#include <string>
#include <utility>
#include <vector>

std::pair<int, int> divmod(int a, int b) { return {a / b, a % b}; }

int sum(const std::vector<int> &nums) {
    return std::accumulate(nums.begin(), nums.end(), 0);
}

std::function<int()> counter() {
    int count = 0;
    return [count]() mutable { return ++count; };
}

int main() {
    auto [q, r] = divmod(17, 5);
    std::cout << "17 / 5: " << q << " remainder " << r << "\n";

    std::cout << "sum: " << sum({1, 2, 3}) << " " << sum({}) << "\n";
    std::vector<int> nums{4, 5, 6};
    std::cout << "sum of a slice: " << sum(nums) << "\n";

    auto shout = [](std::string s) { // a function is a value
        std::transform(s.begin(), s.end(), s.begin(), ::toupper);
        return s;
    };
    std::cout << "shout: " << shout("go") << "\n";

    auto next = counter();
    next();
    next();
    std::cout << "count: " << next() << "\n";
}
