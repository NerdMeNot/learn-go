// Integer division by zero is undefined behaviour: what happens depends on the
// compiler and the machine.
#include <iostream>

int divide(int a, int b) { return a / b; }

int main(int argc, char**) {
    int zero = argc - 1;  // 0 when run with no arguments
    std::cout << "10 / 0 = " << divide(10, zero) << "\n";
}
