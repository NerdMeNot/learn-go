// The C++ habit: a base class method calls a virtual method, and the derived
// class's override runs.
#include <iostream>
#include <string>

struct Animal {
    virtual ~Animal() = default;
    virtual std::string sound() const { return "..."; }
    std::string describe() const { return "It says " + sound(); }
};

struct Dog : Animal {
    std::string sound() const override { return "woof"; }
};

int main() {
    Dog d;
    std::cout << d.describe() << "\n";
}
