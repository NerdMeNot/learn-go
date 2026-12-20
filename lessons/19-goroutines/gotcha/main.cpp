#include <chrono>
#include <iostream>
#include <thread>

void save_report(int total) {
    std::this_thread::sleep_for(std::chrono::milliseconds(50));  // stands in for slow work
    std::cout << "saved report: total " << total << "\n";
}

int main() {
    int total = 3 + 4 + 5;
    std::thread t(save_report, total);  // save in the background
    std::cout << "total: " << total << "\n";
}
