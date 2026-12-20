#include <cstdlib>
#include <iostream>

struct Teardown {
    ~Teardown() { std::cout << "teardown\n"; } // runs when the object goes out of scope
};

int run() {
    std::cout << "tests ran\n";
    return 0;
}

int main() {
    std::cout << "setup\n";
    Teardown guard;
    std::exit(run()); // ends the program without unwinding main's stack
}
