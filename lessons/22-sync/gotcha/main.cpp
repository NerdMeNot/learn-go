#include <iostream>
#include <mutex>
#include <thread>
#include <vector>

struct Counter {
    std::mutex mu;
    int n = 0;
};

// Takes the Counter by value, as Go's value receiver does.
void inc(Counter c) {
    std::lock_guard lock(c.mu);
    c.n++;
}

int main() {
    Counter c;
    {
        std::vector<std::jthread> workers;
        for (int t = 0; t < 4; t++)
            workers.emplace_back([&c] { for (int i = 0; i < 250; i++) inc(c); });
    }
    std::cout << "count: " << c.n << "\n";
}
