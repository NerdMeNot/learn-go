#include <chrono>
#include <format>
#include <iostream>
#include <sstream>

using namespace std::chrono;

int main() {
    sys_seconds start = sys_days{2026y / November / 28} + 15h + 30min;
    seconds timeout = 90s;
    std::cout << "timeout: " << timeout << "\n";

    sys_seconds end = start + timeout;
    std::cout << std::format("end: {:%Y-%m-%d %H:%M:%S}\n", end);
    std::cout << std::format("RFC 3339: {:%FT%TZ}\n", end);

    std::istringstream in("2026-12-25");
    sys_days xmas;
    in >> parse("%F", xmas);
    std::cout << "until Christmas: " << duration_cast<minutes>(xmas - start) << "\n";
    std::cout << std::boolalpha << "before? " << (start < xmas) << "\n";
}
