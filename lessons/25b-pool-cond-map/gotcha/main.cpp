#include <iostream>
#include <string>
#include <string_view>

std::string buf; // one buffer reused by every call

std::string_view greeting(std::string_view name) {
    buf.clear();
    buf.append("hello, ").append(name);
    return buf; // a view of the shared buffer, not a copy
}

int main() {
    std::string_view first = greeting("ana");
    std::string_view second = greeting("bo");
    std::cout << first << "\n" << second << "\n";
}
