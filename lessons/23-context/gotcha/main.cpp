#include <chrono>
#include <iostream>
#include <stop_token>
#include <thread>

using namespace std::chrono_literals;

// process takes a stop token, as a function that does slow work should.
void process(std::stop_token st, int jobs) {
    for (int i = 0; i < jobs; i++) {
        std::this_thread::sleep_for(50ms); // the work for one job
    }
}

int main() {
    auto start = std::chrono::steady_clock::now();
    {
        std::jthread worker(process, 10);
        std::this_thread::sleep_for(100ms);
        worker.request_stop();
        std::cout << "stop requested: true\n";
    } // the jthread joins here, waiting for process to return
    auto ms = std::chrono::duration_cast<std::chrono::milliseconds>(std::chrono::steady_clock::now() - start);
    std::cout << "stopped near the 100ms deadline: " << std::boolalpha << (ms < 200ms) << "\n";
}
