#include <iostream>
#include <string>

// Globals in one file are set in the order they are written, before main.
// Across files the order is not specified (the "static initialization order fiasco").
int trace(const std::string& name, int v) {
    std::cout << "set " << name << " = " << v << "\n";
    return v;
}

int base = trace("base", 21);
int total = trace("total", base * 2);

// A global whose initializer prints plays the part of Go's init.
bool initialized = [] {
    std::cout << "init: total is " << total << "\n";
    return true;
}();

int main() {
    std::cout << "main: total is " << total << "\n";
}
