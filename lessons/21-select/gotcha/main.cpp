#include <atomic>
#include <chrono>
#include <future>
#include <iostream>
#include <string>
#include <thread>

using namespace std::chrono_literals;

std::atomic<bool> finished{false};

std::string search(std::string query) {
    std::this_thread::sleep_for(200ms); // a slow backend
    finished = true;
    return "results for " + query;
}

std::string search_with_timeout(std::string query, std::chrono::milliseconds limit) {
    auto f = std::async(std::launch::async, search, query);
    if (f.wait_for(limit) == std::future_status::ready) return f.get();
    return "search timed out";
} // f is destroyed here, and a std::async future's destructor waits for the task

int main() {
    for (std::string q : {"go", "select", "timeout"}) {
        finished = false;
        auto r = search_with_timeout(q, 50ms);
        std::cout << q << ": " << r << " (search already finished on return: "
                  << std::boolalpha << finished << ")\n";
    }
}
