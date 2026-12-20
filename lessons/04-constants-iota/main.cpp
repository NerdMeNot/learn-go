#include <iostream>

constexpr const char *greeting = "hello";
constexpr int max_retries = 3;

enum class Weekday { Sunday, Monday, Tuesday }; // numbered from 0, like iota

constexpr long KB = 1L << 10;
constexpr long MB = 1L << 20;
constexpr long GB = 1L << 30;

int main() {
    std::cout << greeting << " - retries: " << max_retries << "\n";
    std::cout << "Sunday: " << static_cast<int>(Weekday::Sunday)
              << " Tuesday: " << static_cast<int>(Weekday::Tuesday) << "\n";
    std::cout << "KB: " << KB << " MB: " << MB << " GB: " << GB << "\n";
}
