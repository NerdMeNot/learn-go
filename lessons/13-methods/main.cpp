#include <iostream>
#include <string>

struct Celsius {
    double degrees;
    double fahrenheit() const { return degrees * 9 / 5 + 32; }
};

class Counter {
    std::string name;
    int n = 0;

public:
    explicit Counter(std::string name) : name(std::move(name)) {}
    // const: may read the object, not change it (Go: a value receiver).
    std::string describe() const { return name + "=" + std::to_string(n); }
    // this is a pointer to the object (Go: a pointer receiver).
    void add(int k) { n += k; }
};

int main() {
    Celsius boiling{100};
    std::cout << "boiling: " << boiling.fahrenheit() << "\n";

    Counter c("visits");
    c.add(2);
    c.add(3);
    std::cout << "counter: " << c.describe() << "\n";
}
