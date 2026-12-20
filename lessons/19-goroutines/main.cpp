#include <chrono>
#include <iostream>
#include <sstream>
#include <string>
#include <thread>
#include <vector>

// Stands in for slow work, such as fetching a page.
int word_count(const std::string &text) {
    std::this_thread::sleep_for(std::chrono::milliseconds(50));
    std::istringstream in(text);
    int n = 0;
    for (std::string word; in >> word;) n++;
    return n;
}

int main() {
    std::vector<std::string> pages = {"go is fun", "goroutines are cheap", "a channel connects goroutines"};
    std::vector<int> counts(pages.size());  // one slot per thread
    {
        std::vector<std::jthread> threads;
        for (size_t i = 0; i < pages.size(); i++) {
            threads.emplace_back([&, i] { counts[i] = word_count(pages[i]); });
        }
    }  // each jthread joins when it is destroyed, here
    for (size_t i = 0; i < counts.size(); i++) {
        std::cout << "page " << i << ": " << counts[i] << " words\n";
    }
}
