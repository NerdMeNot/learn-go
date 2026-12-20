#include <iostream>
#include <string>

enum class Role { Admin, Editor, Viewer };

struct User {
    std::string name;
    Role role;
};

int main() {
    User u{.name = "guest"}; // the role is set later, after sign-up
    if (u.role == Role::Admin) {
        std::cout << u.name << " can delete everything\n";
    } else {
        std::cout << u.name << " has limited access\n";
    }
}
