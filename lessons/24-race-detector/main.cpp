#include <iostream>
#include <mutex>
#include <thread>
#include <vector>

int main() {
    std::mutex mu;
    int total = 0;
    {
        // Four threads each add 1 to one shared total, 100,000 times.
        std::vector<std::jthread> threads;
        for (int t = 0; t < 4; t++) {
            threads.emplace_back([&] {
                for (int i = 0; i < 100000; i++) {
                    std::lock_guard lock(mu);
                    total++;
                }
            });
        }
    } // each jthread joins here
    std::cout << "total: " << total << "\n";
}
