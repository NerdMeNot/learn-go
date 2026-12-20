#include <atomic>
#include <iostream>
#include <thread>
#include <vector>

struct Stats {
    std::atomic<long> requests{0};
    std::atomic<long> slowest{0};

    void observe(long ms) {
        requests.fetch_add(1);
        long old = slowest.load();
        // On failure, compare_exchange_weak loads the current value into old: retry.
        while (ms > old && !slowest.compare_exchange_weak(old, ms)) {
        }
    }
};

int main() {
    Stats stats;
    {
        std::vector<std::jthread> handlers;
        for (long w = 0; w < 4; w++)
            handlers.emplace_back([&stats, w] {
                for (long i = 0; i < 1000; i++) stats.observe((i * 7 + w * 13) % 997); // made-up latencies
            });
    } // jthreads join here
    std::cout << "requests: " << stats.requests << "\n";
    std::cout << "slowest: " << stats.slowest << " ms\n";
}
