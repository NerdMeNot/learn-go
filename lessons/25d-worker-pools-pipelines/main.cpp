#include <algorithm>
#include <atomic>
#include <chrono>
#include <iostream>
#include <mutex>
#include <string>
#include <thread>
#include <vector>

int main() {
    std::vector<std::string> words{"pipelines", "go", "worker", "fan", "out", "in"};
    std::vector<std::string> out(words.size());
    std::atomic<size_t> next{0};
    std::mutex mu;
    int running = 0, most = 0;

    {
        std::vector<std::jthread> pool; // three threads: the limit
        for (int k = 0; k < 3; k++) {
            pool.emplace_back([&] {
                for (size_t i; (i = next++) < words.size();) {
                    { std::lock_guard g(mu); most = std::max(most, ++running); }
                    std::this_thread::sleep_for(std::chrono::milliseconds(words[i].size() * 10));
                    std::string s = words[i];
                    std::transform(s.begin(), s.end(), s.begin(), ::toupper);
                    out[i] = s; // each index is written by one thread
                    { std::lock_guard g(mu); running--; }
                }
            });
        }
    } // jthreads join here
    std::cout << "[";
    for (size_t i = 0; i < out.size(); i++) std::cout << (i ? " " : "") << out[i];
    std::cout << "]\ncalls at once, at most: " << most << "\n";
}
