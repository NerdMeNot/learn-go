#include <iostream>
#include <string>
#include <unordered_set>
#include <vector>

// C++ has no interning in the standard library: an unordered_set of strings is the pool,
// and its elements stay put, so pointers to them are stable.
int main() {
    const std::vector<std::string> countries = {"Germany", "Netherlands", "United Kingdom"};
    std::unordered_set<std::string> pool;
    std::vector<const std::string *> interned;
    for (int i = 0; i < 1'000'000; i++) {
        std::string fresh = countries[i % 3]; // a fresh copy, as reading a file would
        interned.push_back(&*pool.insert(std::move(fresh)).first);
    }
    std::cout << "copies kept in the pool: " << pool.size() << '\n';
    std::cout << "same country, same pointer: " << std::boolalpha << (interned[0] == interned[3]) << '\n';
}
