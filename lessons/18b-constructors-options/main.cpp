#include <chrono>
#include <iostream>
#include <sstream>
#include <stdexcept>
#include <string>

class Server {
public:
    // A default argument, and a constructor that throws when the arguments are bad.
    explicit Server(std::string addr, std::chrono::seconds timeout = std::chrono::seconds(30))
        : addr_(std::move(addr)), timeout_(timeout) {
        if (addr_.empty()) throw std::invalid_argument("server: empty address");
    }
    const std::string& addr() const { return addr_; }
    std::chrono::seconds timeout() const { return timeout_; }

private:
    std::string addr_;
    std::chrono::seconds timeout_;
};

int main() {
    Server s("localhost:8080");
    std::cout << "server: " << s.addr() << " " << s.timeout().count() << "s\n";

    try {
        Server bad("", std::chrono::seconds(5));
    } catch (const std::invalid_argument& e) {
        std::cout << "error: " << e.what() << "\n";
    }

    std::ostringstream b; // the default constructor makes it ready
    b << "made by a default constructor, ";
    b << "ready";
    std::cout << b.str() << "\n";
}
