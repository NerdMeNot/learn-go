#include <iostream>
#include <mutex>
#include <string>
#include <thread>
#include <unordered_map>
#include <vector>

class Visits {
    mutable std::mutex mu; // guards by_page
    std::unordered_map<std::string, int> by_page;

public:
    void record(const std::string &page) {
        std::lock_guard lock(mu); // unlocks when it goes out of scope, like Go's defer
        by_page[page]++;
    }
    int count(const std::string &page) const {
        std::lock_guard lock(mu);
        auto it = by_page.find(page);
        return it == by_page.end() ? 0 : it->second;
    }
};

int main() {
    Visits visits;
    std::vector<std::jthread> workers;
    for (int t = 0; t < 4; t++) {
        workers.emplace_back([&visits] {
            for (int i = 0; i < 1000; i++) {
                visits.record("/home");
                if (i % 2 == 0) visits.record("/about");
            }
        });
    }
    workers.clear(); // a jthread joins when it is destroyed
    std::cout << "/home: " << visits.count("/home") << "\n";
    std::cout << "/about: " << visits.count("/about") << "\n";
}
