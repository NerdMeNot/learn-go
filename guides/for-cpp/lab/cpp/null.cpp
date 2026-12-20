// Dereferencing a null pointer is undefined behaviour.
#include <iostream>
#include <string>

struct User { std::string name; };

User* find(int id) { return id == 1 ? new User{"ana"} : nullptr; }

int main() {
    User* u = find(2);
    std::cout << u->name << "\n";
}
