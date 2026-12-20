#include <iostream>

struct Client {
    int timeout;
};

int timeout = 0;

// "init": set up the configuration before anything else uses it.
bool configured = [] {
    timeout = 5;
    return true;
}();

// client is made from the configuration.
Client client{timeout};

int main() {
    std::cout << "client timeout: " << client.timeout << "s\n";
}
