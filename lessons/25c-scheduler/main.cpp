#include <barrier>
#include <chrono>
#include <fstream>
#include <iostream>
#include <string>
#include <thread>
#include <vector>

std::string os_threads() {
    std::ifstream f("/proc/self/status");
    for (std::string line; std::getline(f, line);)
        if (line.starts_with("Threads:")) return line.substr(line.find_first_not_of(" \t", 8));
    return "?";
}

int main() {
    constexpr int tasks = 1000;
    auto start = std::chrono::steady_clock::now();
    std::barrier asleep(tasks + 1);
    std::vector<std::jthread> threads;
    for (int i = 0; i < tasks; i++)
        threads.emplace_back([&] {
            asleep.arrive_and_wait();
            std::this_thread::sleep_for(std::chrono::seconds(1)); // waiting, not computing
        });
    asleep.arrive_and_wait();
    std::cout << "threads asleep: " << tasks << "\n";
    std::cout << "OS threads: " << os_threads() << "\n";
    threads.clear(); // each jthread joins as it is destroyed
    auto ms = std::chrono::duration_cast<std::chrono::milliseconds>(std::chrono::steady_clock::now() - start).count();
    std::cout << "all done in under 2s: " << std::boolalpha << (ms < 2000) << "\n";
}
