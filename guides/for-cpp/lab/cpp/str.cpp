// A std::string is mutable: change one character in place.
#include <iostream>
#include <string>

int main() {
    std::string s = "hello";
    s[0] = 'H';
    std::cout << s << " has " << s.size() << " bytes\n";
}
