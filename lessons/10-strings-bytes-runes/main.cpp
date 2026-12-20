#include <iostream>
#include <sstream>
#include <string>

// The C++ standard library has no UTF-8 decoder; count the bytes that start a character.
static bool starts_char(unsigned char c) { return (c & 0xC0) != 0x80; }

int main() {
    std::string s = "héllo, 世界";
    std::cout << "bytes: " << s.size() << "\n"; // a std::string is bytes, like Go's
    size_t chars = 0;
    for (unsigned char c : s) chars += starts_char(c);
    std::cout << "characters: " << chars << "\n";
    // No "upper" line: std::toupper changes one byte at a time, so it cannot upper-case é.
    std::cout << "has 世界: " << std::boolalpha << (s.find("世界") != std::string::npos) << "\n";

    std::string t = "hé世";
    for (size_t i = 0; i < t.size();) { // i is a byte offset, as in Go
        size_t j = i + 1;
        while (j < t.size() && !starts_char(t[j])) j++;
        std::cout << "at " << i << ": " << t.substr(i, j - i) << "\n";
        i = j;
    }

    std::ostringstream b;
    for (int n = 0; n < 3; n++) b << n << ';';
    std::cout << "built: " << b.str() << "\n";
}
