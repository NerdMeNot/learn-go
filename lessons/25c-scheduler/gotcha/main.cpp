#include <pthread.h>
#include <sched.h>
#include <iostream>
#include <thread>

long counter = 0;

int main() {
    cpu_set_t one;
    CPU_ZERO(&one);
    CPU_SET(0, &one);
    sched_setaffinity(0, sizeof one, &one); // one CPU: one thread runs at a time
    auto work = [] { for (int i = 0; i < 1'000'000; i++) counter++; };
    std::thread a(work), b(work);
    a.join();
    b.join();
    std::cout << "counter: " << counter << "\n";
}
