#include <chrono>
#include <format>
#include <iostream>

using namespace std::chrono;

std::string stamp(sys_seconds t) {
    return std::format("{:%Y-%m-%d %H:%M:%S}", t); // %H: 24-hour; %I would be 12-hour
}

int main() {
    sys_seconds opened = sys_days{2026y / November / 28} + 9h + 15min;
    sys_seconds closed = sys_days{2026y / November / 28} + 15h + 30min;
    std::cout << "opened: " << stamp(opened) << "\n";
    std::cout << "closed: " << stamp(closed) << "\n";
}
