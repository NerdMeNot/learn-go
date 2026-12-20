// The C++ habit: two threads add to one int with no lock.
#include <iostream>
#include <thread>

int count = 0;

void add() {
    for (int i = 0; i < 1000000; i++) count++;
}

int main() {
    std::thread a(add), b(add);
    a.join();
    b.join();
    std::cout << "count = " << count << "\n";
}
