#include <atomic>
#include <chrono>
#include <csignal>
#include <iostream>
#include <mutex>
#include <queue>
#include <thread>
#include <unistd.h>

static std::atomic<bool> stopping{false}; // lock-free, so a handler may set it
static_assert(std::atomic<bool>::is_always_lock_free);

int main() {
    std::signal(SIGTERM, [](int) { stopping = true; });

    std::queue<int> jobs({1, 2, 3});
    std::mutex mu;
    {
        std::jthread worker([&] { // finishes the job in hand, then stops
            for (;;) {
                int n = 0;
                {
                    std::lock_guard g(mu);
                    if (!jobs.empty()) { n = jobs.front(); jobs.pop(); }
                }
                if (n == 0) {
                    if (stopping) { std::cout << "worker: stopping\n"; return; }
                    std::this_thread::sleep_for(std::chrono::milliseconds(10));
                    continue;
                }
                std::this_thread::sleep_for(std::chrono::milliseconds(50)); // the job
                std::cout << "worker: finished job " << n << "\n";
            }
        });
        kill(getpid(), SIGTERM); // what Kubernetes or Ctrl-C would do
    } // the jthread joins here
    std::cout << "main: clean exit\n";
}
