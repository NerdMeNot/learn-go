#include <chrono>
#include <condition_variable>
#include <iostream>
#include <mutex>
#include <stop_token>
#include <string>
#include <thread>
#include <utility>

using namespace std::chrono_literals;

// fetch waits `took`, or less if a stop is requested on its token.
std::string fetch(std::stop_token st, std::string name, std::chrono::milliseconds took) {
    std::mutex m;
    std::condition_variable_any cv;
    std::unique_lock lock(m);
    cv.wait_for(lock, st, took, [] { return false; });
    if (st.stop_requested()) return name + ": stop requested";
    return name + ": done";
}

int main() {
    std::stop_source src;
    // A timer thread asks everything holding this source's token to stop after 100ms.
    std::jthread timer([&src] {
        std::this_thread::sleep_for(100ms);
        src.request_stop();
    });
    for (auto [name, took] : {std::pair{"fast", 10ms}, std::pair{"slow", 500ms}}) {
        std::cout << fetch(src.get_token(), name, took) << "\n";
    }
}
