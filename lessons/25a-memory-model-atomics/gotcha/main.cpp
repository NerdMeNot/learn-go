#include <atomic>
#include <iostream>
#include <thread>
#include <vector>

struct Limiter {
    long limit;
    std::atomic<long> used{0};

    bool allow() {
        if (used.load() < limit) {
            used.fetch_add(1);
            return true;
        }
        return false;
    }
};

int main() {
    int over = 0;
    for (int round = 0; round < 1000; round++) {
        Limiter limiter{100};
        std::atomic<long> admitted{0};
        std::atomic<int> ready{0}; // the four handlers start together
        {
            std::vector<std::jthread> handlers;
            for (int t = 0; t < 4; t++)
                handlers.emplace_back([&] {
                    ready.fetch_add(1);
                    while (ready.load() < 4) {
                    }
                    for (int i = 0; i < 100; i++)
                        if (limiter.allow()) admitted.fetch_add(1);
                });
        }
        if (admitted > 100) over++;
    }
    std::cout << "rounds that let in more than 100 requests: " << over << " of 1000\n";
}
