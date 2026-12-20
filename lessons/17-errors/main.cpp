#include <iostream>
#include <stdexcept>
#include <string>

struct OutOfRange : std::runtime_error {
    using std::runtime_error::runtime_error;
};

int parse_port(const std::string& s) {
    size_t used = 0;
    int n;
    try {
        n = std::stoi(s, &used);
    } catch (const std::invalid_argument& e) {
        throw std::invalid_argument("parse port \"" + s + "\": " + e.what());
    }
    if (used != s.size()) throw std::invalid_argument("parse port \"" + s + "\": trailing characters");
    if (n < 1 || n > 65535) throw OutOfRange("parse port \"" + s + "\": port out of range");
    return n;
}

int main() {
    for (std::string s : {"8080", "eighty", "70000"}) {
        try {
            int port = parse_port(s);
            std::cout << "port: " << port << "\n";
        } catch (const OutOfRange& e) {
            std::cout << "out of range: " << e.what() << "\n";
        } catch (const std::invalid_argument& e) {
            std::cout << "error: " << e.what() << "\n";
        }
    }
}
